package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// CreateContainer создает новый корневой контейнер
func (c *HttpClient) CreateContainer(ctx context.Context, req *dto.CreateContainerRequest) (*dto.CreateContainerResponse, error) {
	if req == nil {
		req = &dto.CreateContainerRequest{}
	}

	result := struct {
		Data dto.CreateContainerResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(req).
		SetResult(&result).
		Post("/api/v1/containers")

	if err != nil {
		return nil, fmt.Errorf("create container error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("create container error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
