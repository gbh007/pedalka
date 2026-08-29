package internal

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
)

func (a *App) Run(ctx context.Context) error {
	e := echo.New()

	e.GET("/api/v1/containers", func(c *echo.Context) error {
		raw := a.data.Load()
		if raw == nil || len(*raw) == 0 {
			return c.JSON(http.StatusOK, struct{}{})
		}

		return c.JSON(http.StatusOK, *raw)
	})

	e.GET("/api/v1/containers/:name", func(c *echo.Context) error {
		name, ok := c.PathValues().Get("name")

		if !ok {
			return c.String(http.StatusServiceUnavailable, "INCORRECT NAME")
		}

		raw := a.data.Load()

		if raw == nil || len(*raw) == 0 {
			return c.String(http.StatusServiceUnavailable, "NO DATA")
		}

		container, ok := (*raw)[name]
		if !ok {
			return c.String(http.StatusServiceUnavailable, "NOT EXISTS")
		}

		if !container.IsOk {
			return c.String(http.StatusServiceUnavailable, "UNHEALTHY")
		}

		return c.String(http.StatusOK, "OK")
	})

	return echo.StartConfig{
		Address:    a.addr,
		HideBanner: true,
		HidePort:   true,
	}.Start(ctx, e)
}
