package dto

type User struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Name     string `json:"name"`
	IsActive bool   `json:"is_active"`
}

type CreateUserRequest struct {
	Login    string  `json:"login"`
	Name     string  `json:"name"`
	Password *string `json:"password,omitempty"`
	IsActive bool    `json:"is_active"`
}

type CreateUserResponse struct {
	ID int `json:"id"`
}

type UpdateUserRequest struct {
	ID       int     `json:"-"`
	Login    string  `json:"login"`
	Name     string  `json:"name"`
	Password *string `json:"password,omitempty"`
	IsActive bool    `json:"is_active"`
}
