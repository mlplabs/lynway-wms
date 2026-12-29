package dto

import "time"

// Agent агент — локальный исполнитель (печать, оборудование, датчики и т.п.)
type Agent struct {
	ID          int        `json:"id"`
	Name        string     `json:"name"`
	Type        string     `json:"type"`
	Description *string    `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	LastSeenAt  *time.Time `json:"last_seen_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// AgentWithToken ответ создания агента или ротации токена. Токен показывается один раз.
type AgentWithToken struct {
	Agent
	Token string `json:"token"`
}

// CreateAgentRequest создание агента; токен генерируется сервером.
type CreateAgentRequest struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Description *string `json:"description,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

// UpdateAgentRequest изменение данных агента без токена.
type UpdateAgentRequest struct {
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Description *string `json:"description,omitempty"`
	IsActive    bool    `json:"is_active"`
}

// AgentTokenResponse новый токен агента после ротации.
type AgentTokenResponse struct {
	Token string `json:"token"`
}
