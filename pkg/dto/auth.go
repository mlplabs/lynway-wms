package dto

// TODO: MeResponse.IsActive актуализировать

// MeResponse информация по токену
type MeResponse struct {
	ID       int    `json:"id"`    // ID пользователя
	Login    string `json:"login"` // Логин
	Name     string `json:"name"`  // Имя пользователя
	IsActive bool   `json:"is_active"`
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
	ID   int    `json:"id" example:"4"`              // ID пользователя
	Name string `json:"name" example:"Иван Сборщик"` // Имя пользователя
}
