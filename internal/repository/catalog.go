package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

var (
	ErrEmptyName            = errors.New("name cannot be empty")
	ErrNotFound             = errors.New("entity not found")
	ErrBarcodeAlreadyExists = errors.New("barcode already assigned to another item")
)

func (r *pgRepository) SearchItems(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}

	const q = `
		SELECT
			id,
			'item' AS type,
			name,
			jsonb_strip_nulls(
				jsonb_build_object(
					'sku', NULLIF(sku, ''),
					'barcode', NULLIF(barcode, '')
				)
			) AS attr
		FROM items
		WHERE
			sku ILIKE $1 || '%'
			OR name ILIKE '%' || $1 || '%'
			OR name % $1
			OR COALESCE(description, '') ILIKE '%' || $1 || '%'
			OR EXISTS (
				SELECT 1
				FROM storage s
				LEFT JOIN item_lots lot ON lot.id = s.lot_id
				LEFT JOIN item_serials srl ON srl.id = s.serial_id
				WHERE s.item_id = items.id
				  AND (
					lot.name ILIKE '%' || $1 || '%'
					OR srl.name ILIKE '%' || $1 || '%'
				  )
			)
		ORDER BY
			(LOWER(sku) = LOWER($1)) DESC,
			(sku ILIKE $1 || '%') DESC,
			similarity(name, $1) DESC,
			id ASC
		LIMIT $2
	`

	rows, err := r.conn.QueryContext(ctx, q, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hits []model.SearchHit
	for rows.Next() {
		var h model.SearchHit
		if err := rows.Scan(&h.ID, &h.Type, &h.Name, &h.Attr); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return hits, nil
}

func (r *pgRepository) SearchItemsByBarcode(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}

	const q = `
		SELECT
			id,
			'barcode' AS type,
			name,
			jsonb_strip_nulls(
				jsonb_build_object(
					'barcode', NULLIF(barcode, ''),
					'sku', NULLIF(sku, '')
				)
			) AS attr
		FROM items
		WHERE
			(barcode <> '' AND (LOWER(barcode) = LOWER($1) OR barcode ILIKE $1 || '%'))
			OR (sku <> '' AND LOWER(sku) = LOWER($1))
		ORDER BY
			(LOWER(barcode) = LOWER($1)) DESC,
			(barcode ILIKE $1 || '%') DESC,
			id ASC
		LIMIT $2
	`

	return r.querySearchHits(ctx, q, query, limit)
}

func (r *pgRepository) SearchItemsByTag(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}

	const q = `
		SELECT
			0 AS id,
			'tag' AS type,
			tag AS name,
			'{}'::jsonb AS attr
		FROM (
			SELECT DISTINCT unnest(tags) AS tag
			FROM items
			WHERE tags IS NOT NULL
		) t
		WHERE tag ILIKE '%' || $1 || '%'
		ORDER BY
			(LOWER(tag) = LOWER($1)) DESC,
			(tag ILIKE $1 || '%') DESC,
			tag ASC
		LIMIT $2
	`

	return r.querySearchHits(ctx, q, query, limit)
}

func (r *pgRepository) querySearchHits(ctx context.Context, sqlQuery, search string, limit int) ([]model.SearchHit, error) {
	rows, err := r.conn.QueryContext(ctx, sqlQuery, search, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hits []model.SearchHit
	for rows.Next() {
		var h model.SearchHit
		if err := rows.Scan(&h.ID, &h.Type, &h.Name, &h.Attr); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func (r *pgRepository) ListItems(ctx context.Context, f model.ListItemsFilter) ([]model.Item, bool, error) {
	query := `
			SELECT i.id, i.name, i.manufacturer_id, COALESCE(m.name, ''), i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
			FROM items i
			LEFT JOIN manufacturers m ON m.id = i.manufacturer_id
			WHERE ($1 = 0 OR i.id < $1)
			  AND (
				$2 = ''
				OR i.name ILIKE '%' || $2 || '%'
				OR i.sku ILIKE '%' || $2 || '%'
				OR i.barcode = $2
				OR EXISTS (
				  SELECT 1
				  FROM unnest(i.tags) AS tag
				  WHERE tag ILIKE '%' || $2 || '%'
				)
				OR EXISTS (
				  SELECT 1
				  FROM storage s
				  LEFT JOIN item_lots lot ON lot.id = s.lot_id
				  LEFT JOIN item_serials srl ON srl.id = s.serial_id
				  WHERE s.item_id = i.id
				    AND (
					  lot.name ILIKE '%' || $2 || '%'
					  OR srl.name ILIKE '%' || $2 || '%'
				    )
				)
			  )
			  AND ($3 = '' OR $3 = ANY(i.tags))
			  AND ($4 = 0 OR i.manufacturer_id = $4)
			  AND (
				NOT $5
				OR EXISTS (
				  SELECT 1
				  FROM storage s
				  JOIN zones z ON z.id = s.zone_id
				  WHERE s.item_id = i.id
					AND z.type = 'STORAGE'
				  GROUP BY s.item_id
				  HAVING SUM(s.quantity) > 0
				)
			  )
			ORDER BY i.id DESC
			LIMIT $6`
	rows, err := r.conn.QueryContext(ctx, query, f.CursorID, f.Query, f.Tag, f.ManufacturerID, f.InStockOnly, f.Limit+1)
	if err != nil {
		return nil, false, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var items []model.Item
	for rows.Next() {
		var it model.Item
		if err := rows.Scan(
			&it.ID, &it.Name, &it.ManufacturerID, &it.ManufacturerName,
			&it.SKU, &it.Barcode, &it.Description, pq.Array(&it.Tags), &it.Attributes,
			&it.CreatedAt, &it.UpdatedAt,
		); err != nil {
			return nil, false, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(items) > f.Limit
	if hasMore {
		items = items[:f.Limit]
	}

	return items, hasMore, nil
}

func (r *pgRepository) ListManufacturers(ctx context.Context, f model.ListManufacturersFilter) ([]model.Manufacturer, bool, error) {
	query := `
		SELECT id, name
		FROM manufacturers
		WHERE ($1 = 0 OR id < $1)
		  AND ($2 = '' OR name ILIKE '%' || $2 || '%')
		ORDER BY id DESC
		LIMIT $3
	`
	rows, err := r.conn.QueryContext(ctx, query, f.CursorID, f.Query, f.Limit+1)
	if err != nil {
		return nil, false, fmt.Errorf("list manufacturers: %w", err)
	}
	defer rows.Close()

	var list []model.Manufacturer
	for rows.Next() {
		var m model.Manufacturer
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, false, fmt.Errorf("scan manufacturer: %w", err)
		}
		list = append(list, m)
	}

	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(list) > f.Limit
	if hasMore {
		list = list[:f.Limit]
	}

	return list, hasMore, nil
}

// ManufacturersSuggest - поиск производителя
func (r *pgRepository) ManufacturersSuggest(ctx context.Context, query string, limit int) ([]model.Manufacturer, error) {
	var rows *sql.Rows

	var err error

	if query == "" {
		rows, err = r.conn.QueryContext(ctx, `
			SELECT id, name FROM public.manufacturers 
			ORDER BY id DESC LIMIT $1`, limit)
	} else {
		rows, err = r.conn.QueryContext(ctx, `
			SELECT id, name FROM public.manufacturers 
			WHERE name % $1 OR name ILIKE '%' || $1 || '%'
			
			ORDER BY word_similarity($1, name) DESC, name ASC 
			LIMIT $2`, query, limit)
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	res := make([]model.Manufacturer, 0)

	for rows.Next() {
		var m model.Manufacturer
		if err := rows.Scan(&m.ID, &m.Name); err != nil {
			return nil, err
		}

		res = append(res, m)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *pgRepository) SearchManufacturers(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}

	const q = `
		SELECT
			id,
			'manufacturer' AS type,
			name,
			'{}'::jsonb AS attr
		FROM manufacturers
		WHERE
			name ILIKE '%' || $1 || '%'
			OR name % $1
		ORDER BY
			(LOWER(name) = LOWER($1)) DESC,
			(name ILIKE $1 || '%') DESC,
			similarity(name, $1) DESC,
			id ASC
		LIMIT $2
	`

	rows, err := r.conn.QueryContext(ctx, q, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hits []model.SearchHit

	for rows.Next() {
		var h model.SearchHit
		if err := rows.Scan(&h.ID, &h.Type, &h.Name, &h.Attr); err != nil {
			return nil, err
		}

		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func (r *pgRepository) GetManufacturerById(ctx context.Context, baseID int) (*model.Manufacturer, error) {
	var res model.Manufacturer
	err := r.conn.QueryRowContext(ctx, `SELECT id, name FROM public.manufacturers WHERE id = $1`, baseID).Scan(&res.ID, &res.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (r *pgRepository) FindManufacturerByName(ctx context.Context, name string) (*model.Manufacturer, error) {
	var res model.Manufacturer

	err := r.conn.QueryRowContext(ctx, `
		SELECT id, name FROM public.manufacturers 
		WHERE LOWER(TRIM(name)) = LOWER($1) 
		LIMIT 1`, name).Scan(&res.ID, &res.Name)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, err
	}

	return &res, nil
}

func (r *pgRepository) CreateManufacturer(ctx context.Context, p *dbo.CreateManufacturerParams) (*model.Manufacturer, error) {
	var res model.Manufacturer

	err := r.conn.QueryRowContext(ctx, `
		INSERT INTO public.manufacturers (name, created_by) VALUES ($1, $2) 
		RETURNING id, name`, p.Name, p.CreatedBy).Scan(&res.ID, &res.Name)
	if err != nil {
		return nil, err
	}

	return &res, nil
}

// ItemsSuggest - поиск номенклатуры
func (r *pgRepository) ItemsSuggest(ctx context.Context, query string, limit int) ([]model.Item, error) {
	var rows *sql.Rows

	var err error

	if query == "" {
		rows, err = r.conn.QueryContext(ctx, `
			SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
			FROM public.items i
			LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
			ORDER BY i.updated_at DESC LIMIT $1`, limit)
	} else {
		rows, err = r.conn.QueryContext(ctx, `
			SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
			FROM public.items i
			LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
			WHERE i.name % $1 
			   OR i.name ILIKE '%' || $1 || '%'
			   OR i.sku ILIKE $1 || '%'
			   OR LOWER(TRIM(i.barcode)) = LOWER($1)
			   OR EXISTS (SELECT 1 FROM unnest(i.tags) t WHERE t ILIKE '%' || $1 || '%')
			   OR EXISTS (
				SELECT 1
				FROM public.storage s
				LEFT JOIN public.item_lots lot ON lot.id = s.lot_id
				LEFT JOIN public.item_serials srl ON srl.id = s.serial_id
				WHERE s.item_id = i.id
				  AND (
					lot.name ILIKE '%' || $1 || '%'
					OR srl.name ILIKE '%' || $1 || '%'
				  )
			   )
			ORDER BY 
				CASE WHEN LOWER(TRIM(i.barcode)) = LOWER($1) THEN 0 WHEN i.sku ILIKE $1 THEN 1 ELSE 2 END,
				word_similarity($1, i.name) DESC,
				i.id DESC
			LIMIT $2`, query, limit)
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	items := make([]model.Item, 0)

	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, it)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *pgRepository) GetItemById(ctx context.Context, baseID int) (*model.Item, error) {
	row := r.conn.QueryRowContext(ctx, `
		SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
		FROM public.items i
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		WHERE i.id = $1`, baseID)

	it, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return &model.Item{}, ErrNotFound
	}
	return &it, err
}

func (r *pgRepository) FindExactItem(ctx context.Context, name string, mfgID *int, sku, barcode *string) (*model.Item, error) {
	row := r.conn.QueryRowContext(ctx, `
		SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
		FROM public.items i
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		WHERE LOWER(TRIM(i.name)) = LOWER($1)
		  AND i.manufacturer_id IS NOT DISTINCT FROM $2
		  AND LOWER(COALESCE(i.sku, '')) = LOWER(COALESCE($3, ''))
		  AND LOWER(COALESCE(i.barcode, '')) = LOWER(COALESCE($4, ''))
		LIMIT 1`, name, mfgID, sku, barcode)

	it, err := scanItem(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &model.Item{}, ErrNotFound
		}

		return nil, err
	}

	return &it, err
}

func (r *pgRepository) CreateItem(ctx context.Context, p *dbo.CreateItemParams) (int, error) {
	var newID int

	err := r.conn.QueryRowContext(ctx, `
		INSERT INTO public.items (name, manufacturer_id, sku, barcode, description, tags, attributes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		p.Name, p.ManufacturerID, p.SKU, p.Barcode, p.Description, pq.Array(p.Tags), p.Attributes, p.CreatedBy,
	).Scan(&newID)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return 0, ErrBarcodeAlreadyExists
		}

		return 0, fmt.Errorf("insert item: %w", err)
	}

	return newID, nil
}

func (r *pgRepository) GetItemStockLocation(ctx context.Context, id int) ([]model.ItemStockLocation, error) {
	res := make([]model.ItemStockLocation, 0)

	rows, err := r.conn.QueryContext(ctx, `
		SELECT 
			w.id, w.name,
			s.zone_id, z.name, z.type,
			s.cell_id, c.name,
			s.container_id, cnt.name,
			s.lot_id, lot.name, s.serial_id, srl.name,
			SUM(s.quantity) AS qty
		FROM public.storage s
		JOIN public.zones z ON z.id = s.zone_id
		JOIN public.warehouses w ON w.id = z.warehouse_id
		LEFT JOIN public.cells c ON c.id = s.cell_id
		LEFT JOIN public.containers cnt ON cnt.id = s.container_id
		LEFT JOIN public.item_lots lot ON lot.id = s.lot_id
		LEFT JOIN public.item_serials srl ON srl.id = s.serial_id
		WHERE s.item_id = $1
		GROUP BY w.id, w.name, s.zone_id, z.name, z.type, s.cell_id, c.name, s.container_id, cnt.name, s.lot_id, lot.name, s.serial_id, srl.name
		HAVING SUM(s.quantity) > 0
		ORDER BY w.id ASC, s.zone_id ASC, s.cell_id NULLS LAST, s.container_id NULLS LAST, s.lot_id NULLS LAST, s.serial_id NULLS LAST`, id)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var loc model.ItemStockLocation
		if err := rows.Scan(
			&loc.WhsID, &loc.WhsName,
			&loc.ZoneID, &loc.ZoneName, &loc.ZoneType,
			&loc.CellID, &loc.CellName,
			&loc.ContainerID, &loc.ContainerName,
			&loc.LotID, &loc.LotName, &loc.SerialID, &loc.SerialName,
			&loc.Quantity,
		); err != nil {
			return nil, err
		}

		res = append(res, loc)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return res, nil
}

func (r *pgRepository) UpdateItem(ctx context.Context, p dbo.UpdateItemParams) error {
	res, err := r.conn.ExecContext(ctx, `
		UPDATE public.items
		SET name            = $1,
		    manufacturer_id = $2,
		    sku             = $3,
		    barcode         = $4,
		    description     = $5,
		    tags            = $6,
		    attributes      = $7,
		    updated_at      = now(),
		    updated_by      = $8
		WHERE id = $9`,
		p.Name, p.ManufacturerID, p.SKU, p.Barcode, p.Description, pq.Array(p.Tags), p.Attributes, p.UpdatedBy, p.ID,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrBarcodeAlreadyExists
		}
		return fmt.Errorf("update item: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

func (r *pgRepository) UpdateManufacturer(ctx context.Context, p *dbo.UpdateManufacturerParams) error {
	res, err := r.conn.ExecContext(ctx, `
		UPDATE public.manufacturers
		SET name            = $1,
		    updated_by      = $2
		WHERE id = $3`,
		p.Name, p.UpdatedBy, p.ID,
	)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return ErrBarcodeAlreadyExists
		}
		return fmt.Errorf("update item: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}

// SearchTags — поиск уникальных существующих тегов из номенклатуры для автокомплита
func (r *pgRepository) SearchTags(ctx context.Context, query string, limit int) ([]string, error) {
	var rows *sql.Rows
	var err error

	if query == "" {
		rows, err = r.conn.QueryContext(ctx, `
			SELECT DISTINCT TRIM(t) AS tag
			FROM public.items, unnest(tags) AS t
			WHERE TRIM(t) <> ''
			ORDER BY tag ASC
			LIMIT $1`, limit)
	} else {
		rows, err = r.conn.QueryContext(ctx, `
			WITH norm_tags AS (
				SELECT DISTINCT TRIM(t) AS tag
				FROM public.items, unnest(tags) AS t
				WHERE TRIM(t) <> ''
			)
			SELECT tag
			FROM norm_tags
			WHERE REPLACE(LOWER(tag), 'ё', 'е') ILIKE '%' || REPLACE(LOWER($1), 'ё', 'е') || '%'
			   OR word_similarity(REPLACE(LOWER($1), 'ё', 'е'), REPLACE(LOWER(tag), 'ё', 'е')) >= 0.35
			ORDER BY
				CASE WHEN REPLACE(LOWER(tag), 'ё', 'е') = REPLACE(LOWER($1), 'ё', 'е') THEN 0
				     WHEN REPLACE(LOWER(tag), 'ё', 'е') ILIKE REPLACE(LOWER($1), 'ё', 'е') || '%' THEN 1
				     ELSE 2 END,
				word_similarity(REPLACE(LOWER($1), 'ё', 'е'), REPLACE(LOWER(tag), 'ё', 'е')) DESC,
				tag ASC
			LIMIT $2`, query, limit)
	}
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tags := make([]string, 0)
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}

		tags = append(tags, tag)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tags, nil
}

var (
	ErrManufacturerInUse = errors.New("manufacturer is assigned to existing items")
	ErrItemHasMovements  = errors.New("item has movements in storage history")
)

func (r *pgRepository) DeleteManufacturer(ctx context.Context, id int) error {
	var inUse bool
	if err := r.conn.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM items WHERE manufacturer_id = $1)
	`, id).Scan(&inUse); err != nil {
		return fmt.Errorf("check manufacturer usage: %w", err)
	}
	if inUse {
		return ErrManufacturerInUse
	}

	res, err := r.conn.ExecContext(ctx, `DELETE FROM manufacturers WHERE id = $1`, id)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23503" {
			return ErrManufacturerInUse
		}
		return fmt.Errorf("delete manufacturer: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteItem удаляет карточку номенклатуры (если по ней нет записей в storage)
// и возвращает список относительных путей файлов из item_images для удаления с диска.
func (r *pgRepository) DeleteItem(ctx context.Context, id int) ([]int, error) {
	var hasMovements bool
	if err := r.conn.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM storage WHERE item_id = $1)
	`, id).Scan(&hasMovements); err != nil {
		return nil, fmt.Errorf("check item movements: %w", err)
	}
	if hasMovements {
		return nil, ErrItemHasMovements
	}

	rows, err := r.conn.QueryContext(ctx, `SELECT id FROM item_images WHERE item_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("list item images before delete: %w", err)
	}
	var imageIDs []int
	for rows.Next() {
		var p int
		if err := rows.Scan(&p); err != nil {
			rows.Close()
			return nil, err
		}
		imageIDs = append(imageIDs, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	res, err := r.conn.ExecContext(ctx, `DELETE FROM items WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("delete item: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, ErrNotFound
	}

	return imageIDs, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanItem(s rowScanner) (model.Item, error) {
	var it model.Item

	var tags pq.StringArray

	err := s.Scan(
		&it.ID, &it.Name, &it.ManufacturerID, &it.ManufacturerName,
		&it.SKU, &it.Barcode, &it.Description, &tags, &it.Attributes, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return model.Item{}, err
	}

	it.Tags = tags
	if it.Tags == nil {
		it.Tags = []string{}
	}

	if len(it.Attributes) == 0 {
		it.Attributes = json.RawMessage(`{}`)
	}
	return it, nil
}
