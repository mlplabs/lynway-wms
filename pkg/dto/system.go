package dto

type SystemInfoResponse struct {
	Version         string `json:"version"`
	Edition         string `json:"edition"`
	DefaultLang     string `json:"default_lang"`
	DefaultTheme    string `json:"default_theme"`
	AuthEnabled     bool   `json:"auth_enabled"`
	RequirePassword bool   `json:"require_password"`
	InstanceName    string `json:"instance_name"`
	Audience        string `json:"audience,omitempty"`
	CarryEnabled    bool   `json:"carry_enabled"`
	ConnectURI      string `json:"connect_uri"`
}
