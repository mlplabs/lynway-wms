package wms

import (
	"context"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func (s *Service) ListWarehouses(ctx context.Context) ([]model.Warehouse, error) {
	rows, err := s.whs.ListWarehouses(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]model.Warehouse, 0, len(rows))
	for _, r := range rows {
		res = append(res, model.Warehouse{
			ID:   r.ID,
			Name: r.Name,
		})
	}
	return res, nil
}

func (s *Service) RenameWarehouse(ctx context.Context, id int, name string) (*model.Warehouse, error) {

	wh, err := s.whs.UpdateWarehouseName(ctx, id, name)
	if err != nil {
		return nil, err
	}

	return &model.Warehouse{
		ID:   wh.ID,
		Name: wh.Name,
	}, nil
}

func (s *Service) ListZonesByWarehouse(ctx context.Context, warehouseID int) ([]model.Zone, error) {
	rows, err := s.whs.ListZonesByWarehouse(ctx, warehouseID)
	if err != nil {
		return nil, err
	}
	res := make([]model.Zone, 0, len(rows))
	for _, r := range rows {
		allowCarry := s.carryEnabled &&
			model.ZoneType(r.Type) != model.ZoneTypeReceiving &&
			model.ZoneType(r.Type) != model.ZoneTypeDispatch

		res = append(res, model.Zone{
			ID:          r.ID,
			Name:        r.Name,
			Type:        r.Type,
			IsSystem:    r.IsSystem,
			WarehouseID: r.WarehouseID,
			HasCells:    r.HasCells,
			AllowCarry:  allowCarry,
		})
	}
	return res, nil
}

func (s *Service) ListCellsByZone(ctx context.Context, zoneID int) ([]model.Cell, error) {
	rows, err := s.whs.ListCellsByZone(ctx, zoneID)
	if err != nil {
		return nil, err
	}
	res := make([]model.Cell, 0, len(rows))
	for _, r := range rows {
		res = append(res, model.Cell{
			ID:            r.ID,
			Name:          r.Name,
			WhsID:         r.WhsID,
			ZoneID:        r.ZoneID,
			PassageID:     r.PassageID,
			RackID:        r.RackID,
			SectionID:     r.SectionID,
			Floor:         r.Floor,
			Number:        r.Number,
			NotAllowedIn:  r.NotAllowedIn,
			NotAllowedOut: r.NotAllowedOut,
		})
	}
	return res, nil
}
