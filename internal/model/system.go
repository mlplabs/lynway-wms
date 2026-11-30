package model

type SystemInfo struct {
	Version         string
	AuthMode        string
	RequirePassword bool
	InstanceName    string
	Audience        string
	PublicURL       string
	CarryEnabled    bool
}
