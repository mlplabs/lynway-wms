package client

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// Scan выполняет универсальный резолв отсканированного кода (QR или ШК/SKU)
func (c *HttpClient) Scan(ctx context.Context, code string) (*dto.ScanResponse, error) {
	result := struct {
		Data dto.ScanResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParam("code", code).
		SetResult(&result).
		Get("/api/v1/scan")

	if err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("scan error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// GetContainerById возвращает детальное содержимое контейнера (1 уровень вложенности)
func (c *HttpClient) GetContainerById(ctx context.Context, id int) (*dto.ContainerDetailsResponse, error) {
	result := struct {
		Data dto.ContainerDetailsResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get(fmt.Sprintf("/api/v1/containers/%d", id))

	if err != nil {
		return nil, fmt.Errorf("container by id error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("container by id error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// GetCellById возвращает детальное содержимое ячейки (1 уровень вложенности)
func (c *HttpClient) GetCellById(ctx context.Context, id int) (*dto.CellDetailsResponse, error) {
	result := struct {
		Data dto.CellDetailsResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get(fmt.Sprintf("/api/v1/cells/%d", id))

	if err != nil {
		return nil, fmt.Errorf("cell by id error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("cell by id error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// GetItemDetails возвращает карточку товара с остатками по локациям
func (c *HttpClient) GetItemDetails(ctx context.Context, id int) (*dto.ItemDetailsResponse, error) {
	result := struct {
		Data dto.ItemDetailsResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get(fmt.Sprintf("/api/v1/items/%d/details", id))

	if err != nil {
		return nil, fmt.Errorf("item details error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("item details error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
