package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// Login выполняет вход по логину/табельному номеру
func (c *HttpClient) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	result := struct {
		Data dto.LoginResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&result).
		Post("/api/v1/auth/login")

	if err != nil {
		return nil, fmt.Errorf("login error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("login error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// GetMe возвращает профиль текущего пользователя
func (c *HttpClient) GetMe(ctx context.Context) (*dto.MeResponse, error) {
	result := struct {
		Data dto.MeResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v1/auth/me")

	if err != nil {
		return nil, fmt.Errorf("get me error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("get me error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
