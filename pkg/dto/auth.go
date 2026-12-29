package dto

// TODO: MeResponse.IsActive актуализировать

// MeResponse информация по токену
type MeResponse struct {
	ID                 int          `json:"id"`    // ID пользователя
	Login              string       `json:"login"` // Логин
	Name               string       `json:"name"`  // Имя пользователя
	IsActive           bool         `json:"is_active"`
	MustChangePassword bool         `json:"must_change_password"`
	Settings           UserSettings `json:"settings"` // Настройки пользователя
	Printers           []MePrinter  `json:"printers"` // Доступные принтеры
}

// UserSettings настройки текущего пользователя.
type UserSettings struct {
	ThermalPrinterID  *int `json:"thermal_printer_id" example:"1"`  // Термопринтер (этикетки)
	DocumentPrinterID *int `json:"document_printer_id" example:"2"` // Обычный принтер (A4)
}

// UpdateUserSettingsRequest обновление настроек текущего пользователя.
type UpdateUserSettingsRequest struct {
	ThermalPrinterID  *int `json:"thermal_printer_id"`  // Термопринтер (этикетки); null — значение по умолчанию
	DocumentPrinterID *int `json:"document_printer_id"` // Обычный принтер (A4); null — значение по умолчанию
}

// MePrinter принтер, доступный для выбора в профиле.
type MePrinter struct {
	ID       int    `json:"id" example:"3"`
	Name     string `json:"name" example:"Zebra ZD421"`
	Type     string `json:"type" example:"thermal"` // thermal | document
	IsOnline bool   `json:"is_online" example:"true"`
}

// ChangePasswordRequest смена пароля текущим пользователем
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password,omitempty"`
	NewPassword     string `json:"new_password"`
}

// LoginRequest запрос авторизации
type LoginRequest struct {
	Login    string `json:"login" example:"picker_04"`              // Логин
	Password string `json:"password,omitempty" example:"secret123"` // Пароль
}

// LoginResponse ответ авторизации
type LoginResponse struct {
	Token string       `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."` // Токен
	User  LoginUserDTO `json:"user"`                                                    // Данные пользователя
}

// LoginUserDTO базовая информация о пользователе
type LoginUserDTO struct {
	ID                 int    `json:"id" example:"4"`              // ID пользователя
	Name               string `json:"name" example:"Иван Сборщик"` // Имя пользователя
	MustChangePassword bool   `json:"must_change_password"`        // Рекомендуется сменить пароль
}
