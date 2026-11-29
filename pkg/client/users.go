package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// GetUsers возвращает список пользователей
func (c *HttpClient) GetUsers(ctx context.Context) ([]dto.User, error) {
	result := struct {
		Data []dto.User `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v1/users")

	if err != nil {
		return nil, fmt.Errorf("get users error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("get users error: %w", errors.New(resp.Status()))
	}

	return result.Data, nil
}

// CreateUser создает нового пользователя и возвращает его ID
func (c *HttpClient) CreateUser(ctx context.Context, req *dto.CreateUserRequest) (int, error) {
	result := struct {
		Data dto.CreateUserResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&result).
		Post("/api/v1/users")

	if err != nil {
		return 0, fmt.Errorf("create user error: %w", err)
	}

	if resp.IsError() {
		return 0, fmt.Errorf("create user error: %w", errors.New(resp.Status()))
	}

	return result.Data.ID, nil
}

// UpdateUser обновляет данные пользователя
func (c *HttpClient) UpdateUser(ctx context.Context, id int, req *dto.UpdateUserRequest) (*dto.User, error) {
	result := struct {
		Data dto.User `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&result).
		Patch(fmt.Sprintf("/api/v1/users/%d", id))

	if err != nil {
		return nil, fmt.Errorf("update user error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("update user error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
