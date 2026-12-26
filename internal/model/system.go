package model

type SystemInfo struct {
	Version         string
	DefaultLang     string
	DefaultTheme    string
	AuthEnabled     bool
	RequirePassword bool
	InstanceName    string
	Audience        string
	PublicURL       string
	CarryEnabled    bool
}
