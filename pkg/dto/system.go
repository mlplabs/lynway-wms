package dto

type SystemInfoResponse struct {
	Version         string `json:"version"`
	DefaultLang     string `json:"default_lang"`
	DefaultTheme    string `json:"default_theme"`
	AuthMode        string `json:"auth_mode"`
	RequirePassword bool   `json:"require_password"`
	InstanceName    string `json:"instance_name"`
	Audience        string `json:"audience,omitempty"`
	CarryEnabled    bool   `json:"carry_enabled"`
	ConnectURI      string `json:"connect_uri"`
}
