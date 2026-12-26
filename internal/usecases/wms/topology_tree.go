package wms

import (
	"context"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func (s *Service) GetWarehouseTopologyTree(ctx context.Context, warehouseID, zoneID int) ([]model.ZoneTreeSummary, error) {
	if warehouseID <= 0 {
		return nil, model.ErrInvalidMovement
	}
	return s.whs.GetWarehouseTopologyTree(ctx, warehouseID, zoneID)
}

func (s *Service) ListCellsFiltered(ctx context.Context, f model.ListCellsFilter) ([]model.Cell, error) {
	if f.WarehouseID <= 0 && f.ZoneID <= 0 {
		return nil, model.ErrInvalidMovement
	}
	f.Query = strings.TrimSpace(f.Query)

	rows, err := s.whs.ListCellsFiltered(ctx, f)
	if err != nil {
		return nil, err
	}
	
	return rows, nil
}
