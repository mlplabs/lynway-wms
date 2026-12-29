package repository

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func parseHistoryCursor(cursor string) (time.Time, string, bool) {
	if cursor == "" {
		return time.Time{}, "(0,0)", false
	}
	parts := strings.SplitN(cursor, ":", 2)
	if len(parts) != 2 || parts[1] == "" {
		return time.Time{}, "(0,0)", false
	}
	ns, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return time.Time{}, "(0,0)", false
	}
	return time.Unix(0, ns).UTC(), parts[1], true
}

func (r *pgRepository) ListHistory(ctx context.Context, f model.HistoryFilter) ([]model.HistoryRow, *string, error) {
	if f.Limit <= 0 || f.Limit > 200 {
		f.Limit = 50
	}

	cTime, cCtid, hasCursor := parseHistoryCursor(f.Cursor)

	query := `
		SELECT
			s.ctid::text AS row_ctid,
			s.row_id,
			s.row_time,
			s.whs_id,
			w.name AS warehouse_name,
			s.zone_id,
			z.name AS zone_name,
			s.cell_id,
			cel.name AS cell_name,
			s.container_id,
			cnt.name AS container_name,
			s.item_id,
			itm.name AS item_name,
			itm.sku AS item_sku,
			s.lot_id,
			lot.name AS lot_name,
			s.serial_id,
			srl.name AS serial_name,
			s.quantity,
			s.created_by,
			COALESCE(u.name, u.login) AS user_name
		FROM public.storage s
		JOIN public.warehouses w ON w.id = s.whs_id
		JOIN public.zones z ON z.id = s.zone_id
		LEFT JOIN public.cells cel ON cel.id = s.cell_id
		LEFT JOIN public.containers cnt ON cnt.id = s.container_id
		LEFT JOIN public.items itm ON itm.id = s.item_id
		LEFT JOIN public.item_lots lot ON lot.id = s.lot_id
		LEFT JOIN public.item_serials srl ON srl.id = s.serial_id
		LEFT JOIN public.users u ON u.id = s.created_by
		WHERE ($1::int IS NULL OR s.whs_id = $1)
		  AND ($2::int IS NULL OR s.zone_id = $2)
		  AND ($3::int IS NULL OR s.cell_id = $3)
		  AND ($4::int IS NULL OR s.container_id = $4)
		  AND ($5::int IS NULL OR s.item_id = $5)
		  AND ($6::int IS NULL OR s.created_by = $6)
		  AND ($7 = '' OR s.row_id = $7)
		  AND (
			  $8 = ''
			  OR ($8 = 'in' AND s.quantity > 0)
			  OR ($8 = 'out' AND s.quantity < 0)
		  )
		  AND (
			  $9 = ''
			  OR itm.name ILIKE '%' || $9 || '%'
			  OR itm.sku ILIKE '%' || $9 || '%'
			  OR cnt.name ILIKE '%' || $9 || '%'
			  OR cel.name ILIKE '%' || $9 || '%'
			  OR lot.name ILIKE '%' || $9 || '%'
			  OR srl.name ILIKE '%' || $9 || '%'
			  OR s.row_id = $9
		  )
		  AND (
			  NOT $10::boolean
			  OR (s.row_time, s.ctid) < ($11, $12::tid)
		  )
		ORDER BY s.row_time DESC, s.ctid DESC
		LIMIT $13
	`

	rows, err := r.conn.QueryContext(ctx, query,
		f.WarehouseID,
		f.ZoneID,
		f.CellID,
		f.ContainerID,
		f.ItemID,
		f.UserID,
		strings.TrimSpace(f.RowID),
		strings.TrimSpace(f.Direction),
		strings.TrimSpace(f.Query),
		hasCursor,
		cTime,
		cCtid,
		f.Limit+1,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("list history: %w", err)
	}
	defer rows.Close()

	var result []model.HistoryRow
	for rows.Next() {
		var row model.HistoryRow
		var rowCtid string
		if err := rows.Scan(
			&rowCtid,
			&row.RowID,
			&row.CreatedAt,
			&row.WarehouseID,
			&row.WarehouseName,
			&row.ZoneID,
			&row.ZoneName,
			&row.CellID,
			&row.CellName,
			&row.ContainerID,
			&row.ContainerName,
			&row.ItemID,
			&row.ItemName,
			&row.ItemSKU,
			&row.LotID,
			&row.LotName,
			&row.SerialID,
			&row.SerialName,
			&row.Quantity,
			&row.UserID,
			&row.UserName,
		); err != nil {
			return nil, nil, fmt.Errorf("scan history row: %w", err)
		}
		row.ID = fmt.Sprintf("%d:%s", row.CreatedAt.UTC().UnixNano(), rowCtid)
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	var nextCursor *string
	if len(result) > f.Limit {
		c := result[f.Limit-1].ID
		nextCursor = &c
		result = result[:f.Limit]
	}

	return result, nextCursor, nil
}
