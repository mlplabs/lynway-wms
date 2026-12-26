package client

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// ListHistory возвращает записи журнала движений из регистра storage
func (c *HttpClient) ListHistory(ctx context.Context, req *dto.ListHistoryRequest) (*dto.ListHistoryResponse, error) {
	if req == nil {
		req = &dto.ListHistoryRequest{}
	}

	r := c.client.R().SetContext(ctx)

	if req.Query != "" {
		r.SetQueryParam("q", req.Query)
	}
	if req.Direction != "" {
		r.SetQueryParam("direction", req.Direction)
	}
	if req.RowID != "" {
		r.SetQueryParam("row_id", req.RowID)
	}
	if req.WarehouseID != nil {
		r.SetQueryParam("warehouse_id", strconv.Itoa(*req.WarehouseID))
	}
	if req.ZoneID != nil {
		r.SetQueryParam("zone_id", strconv.Itoa(*req.ZoneID))
	}
	if req.CellID != nil {
		r.SetQueryParam("cell_id", strconv.Itoa(*req.CellID))
	}
	if req.ContainerID != nil {
		r.SetQueryParam("container_id", strconv.Itoa(*req.ContainerID))
	}
	if req.ItemID != nil {
		r.SetQueryParam("item_id", strconv.Itoa(*req.ItemID))
	}
	if req.UserID != nil {
		r.SetQueryParam("user_id", strconv.Itoa(*req.UserID))
	}
	if req.Cursor != "" {
		r.SetQueryParam("cursor", req.Cursor)
	}
	if req.Limit > 0 {
		r.SetQueryParam("limit", strconv.Itoa(req.Limit))
	}

	result := struct {
		Data dto.ListHistoryResponse `json:"data"`
	}{}

	resp, err := r.
		SetResult(&result).
		Get("/api/v1/history")

	if err != nil {
		return nil, fmt.Errorf("list history error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("list history error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
