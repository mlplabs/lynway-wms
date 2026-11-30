package dto

type SystemInfoResponse struct {
	Version         string `json:"version"`
	AuthMode        string `json:"auth_mode"`
	RequirePassword bool   `json:"require_password"`
	InstanceName    string `json:"instance_name"`
	Audience        string `json:"audience,omitempty"`
	CarryEnabled    bool   `json:"carry_enabled"`
	ConnectURI      string `json:"connect_uri"`
}
