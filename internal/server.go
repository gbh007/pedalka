package internal

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"slices"
	"strings"

	_ "embed"

	"github.com/labstack/echo/v5"
)

func (a *App) Run(ctx context.Context) error {
	e := echo.New()

	e.GET("/", func(c *echo.Context) error {
		buff := &bytes.Buffer{}

		var containers []Container

		raw := a.data.Load()

		if raw != nil {
			containers = make([]Container, 0, len(*raw))

			for _, container := range *raw {
				if (len(container.TraefikHosts) == 0 && container.RawURL == "") || slices.Contains(container.Ignore, "start_page") {
					continue
				}

				containers = append(containers, container)
			}

			slices.SortFunc(containers, func(a, b Container) int {
				return strings.Compare(a.Name, b.Name)
			})
		}

		err := tmpl.Execute(buff, map[string]any{
			"scheme":     c.Scheme(),
			"containers": containers,
		})
		if err != nil {
			return c.String(http.StatusInternalServerError, err.Error())
		}

		return c.HTML(http.StatusOK, buff.String())
	})

	e.GET("/logo.svg", func(c *echo.Context) error {
		return c.Blob(http.StatusOK, "image/svg+xml", logoData)
	})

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

//go:embed logo.svg
var logoData []byte

var tmpl = template.Must(template.New("").Parse(`<!DOCTYPE html>
<head>
    <meta charset='utf-8'>
    <title>Pedalka main page</title>
	<link rel="icon" href="/logo.svg">
    <style>
        body {

            display: flex;
            flex-wrap: wrap;
            gap: 20px 20px;
            justify-content: center;
            align-content: center;
            min-height: 100vh;
            margin: 0;
        }

        div {
            display: flex;
            flex-direction: column;
            min-width: 100px;
            min-height: 100px;
            justify-content: end;
            padding: 10px;
            border-radius: 10px;
            border: 1px solid black;
        }

        a {
            display: flex;
            flex-direction: column;
            text-decoration: none;
            color: black;
            text-align: center;
            gap: 5px 5px;
        }

        img {
            max-width: 100px;
            max-height: 100px;
        }
    </style>
</head>

<body>
{{ range .containers }}
    <div>
		{{ if .RawURL }}
        <a href="{{ .RawURL }}">
		{{ else }}
        <a href="{{ $.scheme }}://{{index .TraefikHosts 0 }}">
		{{ end }}
			{{ if .IconURL }}
            <img src="{{ .IconURL }}">
			{{ end }}
			{{ if .DisplayName }}
            <b>{{ .DisplayName }}</b>
			{{ else }}
            <b>{{ .Name }}</b>
			{{ end }}
        </a>
    </div>
{{ end }}
</body>

</html>`))
