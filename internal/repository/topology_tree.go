package repository

import (
	"context"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) GetWarehouseTopologyTree(ctx context.Context, warehouseID, zoneID int) ([]model.ZoneTreeSummary, error) {
	zRows, err := r.conn.QueryContext(ctx, `
		SELECT id, name, type, is_system
		FROM zones
		WHERE warehouse_id = $1
		  AND ($2 = 0 OR id = $2)
		ORDER BY id ASC
	`, warehouseID, zoneID)
	if err != nil {
		return nil, fmt.Errorf("list zones for tree: %w", err)
	}
	defer zRows.Close()

	zones := make([]model.ZoneTreeSummary, 0)
	zoneIdx := make(map[int]int)

	for zRows.Next() {
		var z model.ZoneTreeSummary
		if err := zRows.Scan(&z.ZoneID, &z.ZoneName, &z.ZoneType, &z.IsSystem); err != nil {
			return nil, err
		}
		z.Sections = make([]model.SectionSummary, 0)
		zoneIdx[z.ZoneID] = len(zones)
		zones = append(zones, z)
	}
	if err := zRows.Err(); err != nil {
		return nil, err
	}
	if len(zones) == 0 {
		return zones, nil
	}

	cRows, err := r.conn.QueryContext(ctx, `
		SELECT
			zone_id,
			section_id,
			passage_id,
			COUNT(*) AS cells_count,
			COUNT(*) FILTER (WHERE not_allowed_in OR not_allowed_out) AS blocked_count,
			COUNT(*) FILTER (WHERE is_service) AS service_count
		FROM cells
		WHERE whs_id = $1
		  AND ($2 = 0 OR zone_id = $2)
		GROUP BY zone_id, section_id, passage_id
		ORDER BY zone_id ASC, section_id ASC, passage_id ASC
	`, warehouseID, zoneID)
	if err != nil {
		return nil, fmt.Errorf("aggregate cells tree: %w", err)
	}
	defer cRows.Close()

	secIdx := make(map[[2]int]int)

	for cRows.Next() {
		var zID, sID, pID, cnt, blk, srv int
		if err := cRows.Scan(&zID, &sID, &pID, &cnt, &blk, &srv); err != nil {
			return nil, err
		}
		zi, ok := zoneIdx[zID]
		if !ok {
			continue
		}

		zones[zi].CellsCount += cnt
		zones[zi].BlockedCount += blk

		key := [2]int{zID, sID}
		si, exists := secIdx[key]
		if !exists {
			si = len(zones[zi].Sections)
			secIdx[key] = si
			zones[zi].Sections = append(zones[zi].Sections, model.SectionSummary{
				SectionID: sID,
				Passages:  make([]model.PassageSummary, 0),
			})
		}

		zones[zi].Sections[si].CellsCount += cnt
		zones[zi].Sections[si].BlockedCount += blk
		zones[zi].Sections[si].Passages = append(zones[zi].Sections[si].Passages, model.PassageSummary{
			PassageID:    pID,
			CellsCount:   cnt,
			BlockedCount: blk,
			ServiceCount: srv,
		})
	}
	if err := cRows.Err(); err != nil {
		return nil, err
	}

	return zones, nil
}

func (r *pgRepository) ListCellsFiltered(ctx context.Context, f model.ListCellsFilter) ([]dbo.Cell, error) {
	rows, err := r.conn.QueryContext(ctx, `
		SELECT 
			id, name, whs_id, zone_id,
			passage_id, rack_id, section_id, floor, number,
			sz_length, sz_width, sz_height, sz_volume, sz_weight,
			is_size_free, is_weight_free,
			not_allowed_in, not_allowed_out, is_service
		FROM cells
		WHERE ($1 = 0 OR whs_id = $1)
		  AND ($2 = 0 OR zone_id = $2)
		  AND ($3::int IS NULL OR section_id = $3)
		  AND ($4::int IS NULL OR passage_id = $4)
		  AND (
			$5 = ''
			OR name ILIKE '%' || $5 || '%'
			OR REPLACE(REPLACE(LOWER(name), '-', ''), ' ', '') ILIKE '%' || REPLACE(REPLACE(LOWER($5), '-', ''), ' ', '') || '%'
			OR (section_id || '-' || passage_id || '-' || rack_id || '-' || floor || '-' || number) LIKE '%' || $5 || '%'
			OR (section_id::text || passage_id::text || rack_id::text || floor::text || number::text) LIKE '%' || REPLACE(REPLACE($5, '-', ''), ' ', '') || '%'
		  )
		ORDER BY 
			zone_id ASC,
			section_id ASC,
			passage_id ASC,
			rack_id ASC,
			floor ASC,
			number ASC,
			name ASC,
			id ASC
		LIMIT 500
	`, f.WarehouseID, f.ZoneID, f.SectionID, f.PassageID, f.Query)
	if err != nil {
		return nil, fmt.Errorf("list cells filtered: %w", err)
	}
	defer rows.Close()

	res := make([]dbo.Cell, 0)
	for rows.Next() {
		var c dbo.Cell
		var SzLength, SzWidth, SzHeight, SzVolume, SzWeight float64 // пока их нет
		if err := rows.Scan(
			&c.ID, &c.Name, &c.WhsID, &c.ZoneID,
			&c.PassageID, &c.RackID, &c.SectionID, &c.Floor, &c.Number,
			&SzLength, &SzWidth, &SzHeight, &SzVolume, &SzWeight,
			&c.IsSizeFree, &c.IsWeightFree,
			&c.NotAllowedIn, &c.NotAllowedOut, &c.IsService,
		); err != nil {
			return nil, fmt.Errorf("scan cell: %w", err)
		}
		res = append(res, c)
	}
	return res, rows.Err()
}
