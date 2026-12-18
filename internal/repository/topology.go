package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) UpdateWarehouseName(ctx context.Context, id int, name string) (*model.Warehouse, error) {
	const query = `
		UPDATE warehouses
		SET name = $1
		WHERE id = $2
		RETURNING id, name
	`
	var wh model.Warehouse
	err := r.conn.QueryRowContext(ctx, query, name, id).Scan(&wh.ID, &wh.Name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("update warehouse name: %w", err)
	}
	return &wh, nil
}

func (r *pgRepository) ListWarehouses(ctx context.Context) ([]dbo.Warehouse, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT id, name
		FROM warehouses
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list warehouses: %w", err)
	}
	defer rows.Close()

	res := make([]dbo.Warehouse, 0)

	for rows.Next() {
		var w dbo.Warehouse
		if err := rows.Scan(&w.ID, &w.Name); err != nil {
			return nil, fmt.Errorf("scan warehouse: %w", err)
		}

		res = append(res, w)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate warehouses: %w", err)
	}
	return res, nil
}

func (r *pgRepository) ListZonesByWarehouse(ctx context.Context, warehouseID int) ([]dbo.Zone, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT 
			z.id,
			z.name,
			z.type,
			z.is_system,
			z.warehouse_id,
			EXISTS (
				SELECT 1 
				FROM cells c 
				WHERE c.zone_id = z.id AND c.is_service = false
			) AS has_cells
		FROM zones z
		WHERE z.warehouse_id = $1
		ORDER BY z.id ASC
	`, warehouseID)
	if err != nil {
		return nil, fmt.Errorf("list zones by warehouse %d: %w", warehouseID, err)
	}
	defer rows.Close()

	res := make([]dbo.Zone, 0)

	for rows.Next() {
		var z dbo.Zone
		if err := rows.Scan(&z.ID, &z.Name, &z.Type, &z.IsSystem, &z.WarehouseID, &z.HasCells); err != nil {
			return nil, fmt.Errorf("scan zone: %w", err)
		}

		res = append(res, z)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate zones: %w", err)
	}
	return res, nil
}

func (r *pgRepository) ListCellsByZone(ctx context.Context, zoneID int) ([]dbo.Cell, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT 
			id,
			name,
			whs_id,
			zone_id,
			passage_id,
			rack_id,
			section_id,
			floor,
			number,
			not_allowed_in,
			not_allowed_out
		FROM cells
		WHERE zone_id = $1 AND is_service = false
		ORDER BY 
			section_id ASC NULLS LAST,
			passage_id ASC NULLS LAST,
			rack_id ASC NULLS LAST,
			floor ASC NULLS LAST,
			number ASC NULLS LAST,
			name ASC,
			id ASC
	`, zoneID)
	if err != nil {
		return nil, fmt.Errorf("list cells by zone %d: %w", zoneID, err)
	}
	defer rows.Close()

	res := make([]dbo.Cell, 0)

	for rows.Next() {
		var c dbo.Cell
		if err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.WhsID,
			&c.ZoneID,
			&c.PassageID,
			&c.RackID,
			&c.SectionID,
			&c.Floor,
			&c.Number,
			&c.NotAllowedIn,
			&c.NotAllowedOut,
		); err != nil {
			return nil, fmt.Errorf("scan cell: %w", err)
		}

		res = append(res, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate cells: %w", err)
	}
	return res, nil
}
