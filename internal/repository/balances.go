package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func parseBalanceCursor(cursor string) (whs, zone, cell, cnt, itm, lot, serial int, ok bool) {
	if cursor == "" {
		return 0, 0, 0, 0, 0, 0, 0, false
	}
	parts := strings.Split(cursor, ":")
	if len(parts) != 5 && len(parts) != 7 {
		return 0, 0, 0, 0, 0, 0, 0, false
	}
	vals := make([]int, len(parts))
	for i, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil {
			return 0, 0, 0, 0, 0, 0, 0, false
		}
		vals[i] = v
	}
	if len(vals) == 5 {
		return vals[0], vals[1], vals[2], vals[3], vals[4], 0, 0, true
	}
	return vals[0], vals[1], vals[2], vals[3], vals[4], vals[5], vals[6], true
}

func (r *pgRepository) ListBalances(ctx context.Context, f model.BalanceFilter) ([]model.BalanceRow, *string, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}

	cWhs, cZone, cCell, cCnt, cItm, cLot, cSerial, hasCursor := parseBalanceCursor(f.Cursor)

	// Запрашиваем limit + 1 для определения next_cursor
	query := `
		WITH aggregated AS (
			SELECT
				s.whs_id,
				s.zone_id,
				s.cell_id,
				s.container_id,
				s.item_id,
				s.lot_id,
				s.serial_id,
				SUM(s.quantity)::int AS quantity
			FROM public.storage s
			WHERE ($1::int IS NULL OR s.whs_id = $1)
			  AND ($2::int IS NULL OR s.zone_id = $2)
			  AND ($3::int IS NULL OR s.cell_id = $3)
			  AND ($4::int IS NULL OR s.container_id = $4)
			  AND ($5::int IS NULL OR s.item_id = $5)
			GROUP BY s.whs_id, s.zone_id, s.cell_id, s.container_id, s.item_id, s.lot_id, s.serial_id
			HAVING SUM(s.quantity) > 0
		),
		filtered AS (
			SELECT
				a.whs_id,
				a.zone_id,
				a.cell_id,
				a.container_id,
				a.item_id,
				a.lot_id,
				a.serial_id,
				a.quantity,
				CASE WHEN a.item_id IS NULL THEN 'empty_container' ELSE 'item' END AS row_type
			FROM aggregated a
			WHERE
				-- Если это запись самого контейнера (item_id IS NULL), показываем её ТОЛЬКО если контейнер пуст
				-- (в нём нет товаров и нет дочерних контейнеров)
				(
					a.item_id IS NOT NULL
					OR (
						NOT EXISTS (
							SELECT 1
							FROM public.storage s_in
							WHERE s_in.container_id = a.container_id
							  AND s_in.item_id IS NOT NULL
							GROUP BY s_in.item_id, s_in.lot_id, s_in.serial_id
							HAVING SUM(s_in.quantity) > 0
						)
						AND NOT EXISTS (
							SELECT 1
							FROM public.containers c_child
							WHERE c_child.parent_id = a.container_id
						)
					)
				)
				AND ($6 = '' OR ($6 = 'item' AND a.item_id IS NOT NULL) OR ($6 = 'empty_container' AND a.item_id IS NULL))
				AND (
					NOT $7::boolean
					OR (a.whs_id, a.zone_id, COALESCE(a.cell_id, 0), COALESCE(a.container_id, 0), COALESCE(a.item_id, 0), COALESCE(a.lot_id, 0), COALESCE(a.serial_id, 0))
					   > ($8, $9, $10, $11, $12, $13, $14)
				)
		)
		SELECT
			f.row_type,
			f.whs_id,
			w.name AS warehouse_name,
			f.zone_id,
			z.name AS zone_name,
			f.cell_id,
			cel.name AS cell_name,
			f.container_id,
			cnt.name AS container_name,
			cp.path AS container_path,
			f.item_id,
			itm.name AS item_name,
			itm.sku AS item_sku,
			itm.barcode AS item_barcode,
			f.lot_id,
			lot.name AS lot_name,
			f.serial_id,
			srl.name AS serial_name,
			f.quantity
		FROM filtered f
		JOIN public.warehouses w ON w.id = f.whs_id
		JOIN public.zones z ON z.id = f.zone_id
		LEFT JOIN public.cells cel ON cel.id = f.cell_id
		LEFT JOIN public.containers cnt ON cnt.id = f.container_id
		LEFT JOIN public.items itm ON itm.id = f.item_id
		LEFT JOIN public.item_lots lot ON lot.id = f.lot_id
		LEFT JOIN public.item_serials srl ON srl.id = f.serial_id
		-- Строим цепочку вложенности только для строк с контейнером (напр. "Паллета #1 / Короб #4")
		LEFT JOIN LATERAL (
			WITH RECURSIVE chain AS (
				SELECT id, parent_id, COALESCE(name, 'Контейнер #' || id) AS name, 1 AS lvl
				FROM public.containers
				WHERE id = f.container_id
				UNION ALL
				SELECT p.id, p.parent_id, COALESCE(p.name, 'Контейнер #' || p.id), ch.lvl + 1
				FROM public.containers p
				JOIN chain ch ON ch.parent_id = p.id
			)
			SELECT string_agg(name, ' / ' ORDER BY lvl DESC) AS path
			FROM chain
		) cp ON f.container_id IS NOT NULL
		WHERE (
			$15 = ''
			OR itm.name ILIKE '%' || $15 || '%'
			OR itm.sku ILIKE '%' || $15 || '%'
			OR itm.barcode ILIKE '%' || $15 || '%'
			OR cel.name ILIKE '%' || $15 || '%'
			OR cnt.name ILIKE '%' || $15 || '%'
			OR lot.name ILIKE '%' || $15 || '%'
			OR srl.name ILIKE '%' || $15 || '%'
		)
		ORDER BY f.whs_id ASC, f.zone_id ASC, COALESCE(f.cell_id, 0) ASC, COALESCE(f.container_id, 0) ASC, COALESCE(f.item_id, 0) ASC, COALESCE(f.lot_id, 0) ASC, COALESCE(f.serial_id, 0) ASC
		LIMIT $16
	`

	rows, err := r.conn.QueryContext(ctx, query,
		f.WarehouseID, f.ZoneID, f.CellID, f.ContainerID, f.ItemID,
		f.RowType,
		hasCursor, cWhs, cZone, cCell, cCnt, cItm, cLot, cSerial,
		strings.TrimSpace(f.Query),
		f.Limit+1,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("list balances: %w", err)
	}
	defer rows.Close()

	var result []model.BalanceRow
	for rows.Next() {
		var row model.BalanceRow
		if err := rows.Scan(
			&row.RowType,
			&row.WarehouseID,
			&row.WarehouseName,
			&row.ZoneID,
			&row.ZoneName,
			&row.CellID,
			&row.CellName,
			&row.ContainerID,
			&row.ContainerName,
			&row.ContainerPath,
			&row.ItemID,
			&row.ItemName,
			&row.ItemSKU,
			&row.ItemBarcode,
			&row.LotID,
			&row.LotName,
			&row.SerialID,
			&row.SerialName,
			&row.Quantity,
		); err != nil {
			return nil, nil, fmt.Errorf("scan balance row: %w", err)
		}

		cellVal, cntVal, itmVal, lotVal, serialVal := 0, 0, 0, 0, 0
		if row.CellID != nil {
			cellVal = *row.CellID
		}
		if row.ContainerID != nil {
			cntVal = *row.ContainerID
		}
		if row.ItemID != nil {
			itmVal = *row.ItemID
		}
		if row.LotID != nil {
			lotVal = *row.LotID
		}
		if row.SerialID != nil {
			serialVal = *row.SerialID
		}
		row.ID = fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d", row.WarehouseID, row.ZoneID, cellVal, cntVal, itmVal, lotVal, serialVal)

		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	var nextCursor *string
	if len(result) > f.Limit {
		last := result[f.Limit-1].ID
		nextCursor = &last
		result = result[:f.Limit]
	}

	return result, nextCursor, nil
}
