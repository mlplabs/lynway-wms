package client

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// ListBalances возвращает список складских остатков с фильтрацией и курсорной пагинацией
func (c *HttpClient) ListBalances(ctx context.Context, req *dto.ListBalancesRequest) (*dto.ListBalancesResponse, error) {
	if req == nil {
		req = &dto.ListBalancesRequest{}
	}

	r := c.client.R().SetContext(ctx)

	if req.Query != "" {
		r.SetQueryParam("q", req.Query)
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
	if req.RowType != "" {
		r.SetQueryParam("row_type", req.RowType)
	}
	if req.Cursor != "" {
		r.SetQueryParam("cursor", req.Cursor)
	}
	if req.Limit > 0 {
		r.SetQueryParam("limit", strconv.Itoa(req.Limit))
	}

	result := struct {
		Data dto.ListBalancesResponse `json:"data"`
	}{}

	resp, err := r.
		SetResult(&result).
		Get("/api/v1/balances")

	if err != nil {
		return nil, fmt.Errorf("list balances error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("list balances error: %w", errors.New(resp.Status()))
	}

	return &result.Data, nil
}
