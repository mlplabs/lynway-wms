package model

type Me struct {
	ID                 int
	Login              string
	Name               string
	IsActive           bool
	MustChangePassword bool
	Settings           UserSettings
	Printers           []Printer
}

type UserSettings struct {
	ThermalPrinterID  *int
	DocumentPrinterID *int
}

type TokenClaims struct {
	LocalUserID int // ID пользователя в локальной БД WMS
}

type UserInfo struct {
	ID                 int
	Login              string
	Name               string
	PasswordHash       *string
	ExternalSub        *string
	IsActive           bool
	MustChangePassword bool
}
