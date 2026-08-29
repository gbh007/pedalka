package internal

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/filters"
)

var traefikHostRgx = regexp.MustCompile("Host\\(`([^`]+)`\\)")

func (a App) RunRefresher(ctx context.Context, period time.Duration) {
	ticker := time.NewTicker(period)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			data, err := a.Scan(ctx)
			if err != nil {
				a.logger.ErrorContext(ctx, "fail refresh container state", "error", err)
			} else {
				a.data.Store(&data)
			}
		}
	}
}

func (a App) Scan(ctx context.Context) (map[string]Container, error) {
	list, err := a.c.ContainerList(ctx, container.ListOptions{
		Filters: filters.NewArgs(
			filters.Arg("status", "running"),
		),
	})
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}

	result := make(map[string]Container, len(list))

	for _, v := range list {
		if len(v.Names) == 0 {
			a.logger.ErrorContext(ctx, "empty container names", "id", v.ID)

			continue
		}

		if len(v.Names) > 1 {
			a.logger.WarnContext(ctx, "more that 1 container name", "id", v.ID, "names", v.Names)
		}

		cnt := Container{
			Name:         strings.TrimPrefix(v.Names[0], "/"),
			IsOk:         true,
			DisplayName:  v.Labels["pedalka.display-name"],
			IconURL:      v.Labels["pedalka.icon-url"],
			RawURL:       v.Labels["pedalka.raw-url"],
			Ignore:       strings.Split(v.Labels["pedalka.ignore"], ","),
			TraefikHosts: extractTraefikHosts(v.Labels),
		}

		if v.State != container.StateRunning {
			cnt.IsOk = false
		} else {
			info, err := a.c.ContainerInspect(ctx, v.ID)
			if err != nil {
				return nil, fmt.Errorf("get container %q info: %w", v.ID, err)
			}

			if info.State.Restarting {
				cnt.IsOk = false
			} else if info.State.Health != nil &&
				info.State.Health.Status == container.Unhealthy {
				cnt.IsOk = false
			} else {
				t, err := time.Parse(time.RFC3339Nano, info.State.StartedAt)
				if err != nil {
					return nil, fmt.Errorf("parse container %q start time: %w", v.ID, err)
				}

				if time.Since(t) < a.minLifeTime {
					cnt.IsOk = false
				}
			}
		}

		result[cnt.Name] = cnt

	}

	return result, nil
}

func extractTraefikHosts(labels map[string]string) []string {
	result := []string{}

	for l, v := range labels {
		if strings.HasPrefix(l, "traefik.http.routers.") && strings.HasSuffix(l, ".rule") {
			for _, m := range traefikHostRgx.FindAllStringSubmatch(v, -1) {
				if len(m) != 2 {
					continue
				}

				h := strings.TrimSpace(m[1])
				if h != "" {
					result = append(result, h)
				}
			}
		}
	}

	slices.Sort(result)
	result = slices.Compact(result)

	return result
}
