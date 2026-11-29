package model

type SystemInfoResponse struct {
	Version         string
	AuthMode        string
	RequirePassword bool
	Audience        string
}
