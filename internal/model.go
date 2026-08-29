package internal

type Container struct {
	Name string `json:"name"`
	IsOk bool   `json:"is_ok"`

	DisplayName  string   `json:"display_name"`
	IconURL      string   `json:"icon_url"`
	RawURL       string   `json:"raw_url"`
	TraefikHosts []string `json:"traefik_hosts"`
	Ignore       []string `json:"ignore"`
}
