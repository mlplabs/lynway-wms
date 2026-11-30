package client

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// ListWarehouses возвращает список складов
func (c *HttpClient) ListWarehouses(ctx context.Context) (*dto.WarehousesResponse, error) {
	result := struct {
		Data dto.WarehousesResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetResult(&result).
		Get("/api/v1/warehouses")

	if err != nil {
		return nil, fmt.Errorf("list warehouses error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("list warehouses error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// ListZones возвращает список зон склада
func (c *HttpClient) ListZones(ctx context.Context, warehouseID int) (*dto.ZonesResponse, error) {
	result := struct {
		Data dto.ZonesResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParam("warehouse_id", strconv.Itoa(warehouseID)).
		SetResult(&result).
		Get("/api/v1/zones")

	if err != nil {
		return nil, fmt.Errorf("list zones error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("list zones error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}

// ListCells возвращает список ячеек зоны
func (c *HttpClient) ListCells(ctx context.Context, zoneID int) (*dto.CellsResponse, error) {
	result := struct {
		Data dto.CellsResponse `json:"data"`
	}{}
	resp, err := c.client.R().
		SetContext(ctx).
		SetQueryParam("zone_id", strconv.Itoa(zoneID)).
		SetResult(&result).
		Get("/api/v1/cells")

	if err != nil {
		return nil, fmt.Errorf("list cells error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("list cells error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
