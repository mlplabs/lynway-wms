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

	res := make([]model.Cell, 0, len(rows))
	for _, r := range rows {
		res = append(res, model.Cell{
			ID:        r.ID,
			Name:      r.Name,
			WhsID:     r.WhsID,
			ZoneID:    r.ZoneID,
			PassageID: r.PassageID,
			RackID:    r.RackID,
			SectionID: r.SectionID,
			Floor:     r.Floor,
			Number:    r.Number,
			//SzLength:      r.SzLength,
			//SzWidth:       r.SzWidth,
			//SzHeight:      r.SzHeight,
			//SzVolume:      r.SzVolume,
			//SzWeight:      r.SzWeight,
			IsSizeFree:    r.IsSizeFree,
			IsWeightFree:  r.IsWeightFree,
			NotAllowedIn:  r.NotAllowedIn,
			NotAllowedOut: r.NotAllowedOut,
			IsService:     r.IsService,
		})
	}
	return res, nil
}
