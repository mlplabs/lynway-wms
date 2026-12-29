package wms

import (
	"context"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) ListBalances(ctx context.Context, req *dto.ListBalancesRequest) (*dto.ListBalancesResponse, error) {
	if req == nil {
		req = &dto.ListBalancesRequest{}
	}

	limit := req.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	rowType := strings.TrimSpace(req.RowType)
	if rowType != "" && rowType != "item" && rowType != "empty_container" {
		rowType = ""
	}

	rows, nextCursor, err := s.whs.ListBalances(ctx, model.BalanceFilter{
		Query:       strings.TrimSpace(req.Query),
		WarehouseID: req.WarehouseID,
		ZoneID:      req.ZoneID,
		CellID:      req.CellID,
		ContainerID: req.ContainerID,
		ItemID:      req.ItemID,
		RowType:     rowType,
		Cursor:      strings.TrimSpace(req.Cursor),
		Limit:       limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list balances: %w", err)
	}

	items := make([]dto.BalanceItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.BalanceItem{
			ID:            r.ID,
			RowType:       r.RowType,
			WarehouseID:   r.WarehouseID,
			WarehouseName: r.WarehouseName,
			ZoneID:        r.ZoneID,
			ZoneName:      r.ZoneName,
			CellID:        r.CellID,
			CellName:      r.CellName,
			ContainerID:   r.ContainerID,
			ContainerName: r.ContainerName,
			ContainerPath: r.ContainerPath,
			ItemID:        r.ItemID,
			ItemName:      r.ItemName,
			ItemSKU:       r.ItemSKU,
			ItemBarcode:   r.ItemBarcode,
			LotID:         r.LotID,
			LotName:       r.LotName,
			SerialID:      r.SerialID,
			SerialName:    r.SerialName,
			Quantity:      r.Quantity,
		})
	}

	return &dto.ListBalancesResponse{
		Items:      items,
		NextCursor: nextCursor,
	}, nil
}
