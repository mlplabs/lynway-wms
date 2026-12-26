package client

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

type ListCellsParams struct {
	WarehouseID int
	ZoneID      int
	SectionID   *int
	PassageID   *int
	Query       string
}

func (c *HttpClient) GetWarehouseTopologyTree(ctx context.Context, warehouseID, zoneID int) (*dto.WarehouseTreeResponse, error) {
	req := c.client.R().
		SetContext(ctx).
		SetQueryParam("warehouse_id", strconv.Itoa(warehouseID))

	if zoneID > 0 {
		req.SetQueryParam("zone_id", strconv.Itoa(zoneID))
	}

	var out struct {
		Data dto.WarehouseTreeResponse `json:"data"`
	}
	req.SetResult(&out)

	resp, err := req.Get("/api/v1/topology/tree")
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("GET /api/v1/topology/tree failed: status %d", resp.StatusCode())
	}

	return &out.Data, nil
}

func (c *HttpClient) ListCellsFiltered(ctx context.Context, p ListCellsParams) (dto.CellsResponse, error) {
	req := c.client.R().SetContext(ctx)

	if p.WarehouseID > 0 {
		req.SetQueryParam("warehouse_id", strconv.Itoa(p.WarehouseID))
	}
	if p.ZoneID > 0 {
		req.SetQueryParam("zone_id", strconv.Itoa(p.ZoneID))
	}
	if p.SectionID != nil {
		req.SetQueryParam("section_id", strconv.Itoa(*p.SectionID))
	}
	if p.PassageID != nil {
		req.SetQueryParam("passage_id", strconv.Itoa(*p.PassageID))
	}
	if p.Query != "" {
		req.SetQueryParam("q", p.Query)
	}

	var out struct {
		Data dto.CellsResponse `json:"data"`
	}
	req.SetResult(&out)

	resp, err := req.Get("/api/v1/topology/cells")
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("GET /api/v1/topology/cells failed: status %d", resp.StatusCode())
	}

	return out.Data, nil
}
