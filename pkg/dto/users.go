package dto

type User struct {
	ID                 int    `json:"id"`
	Login              string `json:"login"`
	Name               string `json:"name"`
	IsActive           bool   `json:"is_active"`
	MustChangePassword bool   `json:"must_change_password"`
}

type CreateUserRequest struct {
	Login              string  `json:"login"`
	Name               string  `json:"name"`
	Password           *string `json:"password,omitempty"`
	IsActive           bool    `json:"is_active"`
	MustChangePassword bool    `json:"must_change_password"`
}

type CreateUserResponse struct {
	ID int `json:"id"`
}

type UpdateUserRequest struct {
	ID                 int     `json:"-"`
	Login              string  `json:"login"`
	Name               string  `json:"name"`
	Password           *string `json:"password,omitempty"`
	IsActive           bool    `json:"is_active"`
	MustChangePassword bool    `json:"must_change_password"`
}
