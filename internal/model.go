package internal

type Container struct {
	Name         string   `json:"name"`
	IsOk         bool     `json:"is_ok"`
	TraefikHosts []string `json:"traefik_hosts"`
}
