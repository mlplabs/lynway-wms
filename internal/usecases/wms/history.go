package wms

import (
	"context"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) ListHistory(ctx context.Context, req *dto.ListHistoryRequest) (*dto.ListHistoryResponse, error) {
	if req == nil {
		req = &dto.ListHistoryRequest{}
	}

	limit := req.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	dir := strings.TrimSpace(req.Direction)
	if dir != "" && dir != "in" && dir != "out" {
		dir = ""
	}

	rows, nextCursor, err := s.whs.ListHistory(ctx, model.HistoryFilter{
		Query:       strings.TrimSpace(req.Query),
		Direction:   dir,
		RowID:       strings.TrimSpace(req.RowID),
		WarehouseID: req.WarehouseID,
		ZoneID:      req.ZoneID,
		CellID:      req.CellID,
		ContainerID: req.ContainerID,
		ItemID:      req.ItemID,
		UserID:      req.UserID,
		Cursor:      strings.TrimSpace(req.Cursor),
		Limit:       limit,
	})
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}

	items := make([]dto.HistoryItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, dto.HistoryItem{
			ID:            r.ID,
			RowID:         r.RowID,
			CreatedAt:     r.CreatedAt,
			WarehouseID:   r.WarehouseID,
			WarehouseName: r.WarehouseName,
			ZoneID:        r.ZoneID,
			ZoneName:      r.ZoneName,
			CellID:        r.CellID,
			CellName:      r.CellName,
			ContainerID:   r.ContainerID,
			ContainerName: r.ContainerName,
			ItemID:        r.ItemID,
			ItemName:      r.ItemName,
			ItemSKU:       r.ItemSKU,
			LotID:         r.LotID,
			LotName:       r.LotName,
			SerialID:      r.SerialID,
			SerialName:    r.SerialName,
			Quantity:      r.Quantity,
			UserID:        r.UserID,
			UserName:      r.UserName,
		})
	}

	return &dto.ListHistoryResponse{
		Items:      items,
		NextCursor: nextCursor,
	}, nil
}
