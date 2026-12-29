package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
)

// FindItemsByExactCode ищет точное совпадение по штрихкоду (приоритет 1) или SKU (приоритет 2).
func (r *pgRepository) FindItemsByExactCode(ctx context.Context, code string) ([]model.Item, error) {
	// 1. Проверяем уникальный индекс по barcode
	row := r.conn.QueryRowContext(ctx, `
		SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
		FROM public.items i
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		WHERE LOWER(TRIM(i.barcode)) = LOWER(TRIM($1))
		LIMIT 1`, code)

	it, err := scanItem(row)
	if err == nil {
		return []model.Item{it}, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// 2. Ищем точное совпадение по SKU (может быть несколько позиций)
	rows, err := r.conn.QueryContext(ctx, `
		SELECT i.id, i.name, i.manufacturer_id, m.name, i.sku, i.barcode, i.description, i.tags, i.attributes, i.created_at, i.updated_at
		FROM public.items i
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		WHERE LOWER(TRIM(i.sku)) = LOWER(TRIM($1))
		ORDER BY i.id ASC`, code)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []model.Item

	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, ErrNotFound
	}

	return items, nil
}

// GetContainerDetails возвращает рентген контейнера: метаданные, локацию, дочерние контейнеры (1 ур.) и товары (1 ур.).
func (r *pgRepository) GetContainerDetails(ctx context.Context, id int) (*model.ContainerDetails, error) {
	var res model.ContainerDetails

	var parentName sql.NullString

	err := r.conn.QueryRowContext(ctx, `
		SELECT c.id, c.name, c.type, c.parent_id, c.root_id, c.depth, p.name
		FROM public.containers c
		LEFT JOIN public.containers p ON p.id = c.parent_id
		WHERE c.id = $1`, id).Scan(
		&res.ID, &res.Name, &res.Type, &res.ParentID, &res.RootID, &res.Depth, &parentName,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get container %d: %w", id, err)
	}

	// Текущая локация контейнера (если он размещен в storage с остатком > 0)
	var loc model.ContainerLocationInfo

	err = r.conn.QueryRowContext(ctx, `
		SELECT s.whs_id, w.name, s.zone_id, z.name, z.type, s.cell_id, cl.name
		FROM public.storage s
		JOIN public.warehouses w ON w.id = s.whs_id
		JOIN public.zones z ON z.id = s.zone_id
		LEFT JOIN public.cells cl ON cl.id = s.cell_id
		WHERE s.container_id = $1 AND s.item_id IS NULL
		GROUP BY s.whs_id, w.name, s.zone_id, z.name, z.type, s.cell_id, cl.name
		HAVING SUM(s.quantity) > 0
		LIMIT 1`, id).Scan(
		&loc.WhsID, &loc.WhsName, &loc.ZoneID, &loc.ZoneName, &loc.ZoneType, &loc.CellID, &loc.CellName,
	)
	if err == nil {
		loc.ParentID = res.ParentID
		if parentName.Valid {
			loc.ParentName = &parentName.String
		}

		res.Location = &loc
	} else if !errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("get container location %d: %w", id, err)
	}

	// Дочерние контейнеры 1-го уровня (parent_id = id)
	res.Containers = make([]model.NestedContainerEntry, 0)

	cRows, err := r.conn.QueryContext(ctx, `
		SELECT c.id, c.name, c.type, c.depth,
		       (
		           SELECT COUNT(*)
		           FROM (
		               SELECT s.item_id
		               FROM public.storage s
		               WHERE s.container_id = c.id AND s.item_id IS NOT NULL
		               GROUP BY s.item_id, s.lot_id, s.serial_id
		               HAVING SUM(s.quantity) > 0
		           ) active_items
		       ) AS items_count,
		       (
		           SELECT COUNT(*)
		           FROM public.containers sub
		           WHERE sub.parent_id = c.id
		       ) AS child_containers_count
		FROM public.containers c
		WHERE c.parent_id = $1
		ORDER BY c.id ASC`, id)
	if err != nil {
		return nil, fmt.Errorf("get child containers for %d: %w", id, err)
	}
	defer cRows.Close()

	for cRows.Next() {
		var child model.NestedContainerEntry
		if err := cRows.Scan(&child.ID, &child.Name, &child.Type, &child.Depth, &child.ItemsCount, &child.ChildContainersCount); err != nil {
			return nil, err
		}

		res.Containers = append(res.Containers, child)
	}

	if err = cRows.Err(); err != nil {
		return nil, err
	}

	// Товары, лежащие непосредственно в этом контейнере (container_id = id)
	res.Items = make([]model.StockItemEntry, 0)

	iRows, err := r.conn.QueryContext(ctx, `
		SELECT s.item_id, i.name, m.name, i.sku, i.barcode, s.lot_id, lot.name, s.serial_id, srl.name, SUM(s.quantity) AS qty
		FROM public.storage s
		JOIN public.items i ON i.id = s.item_id
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		LEFT JOIN public.item_lots lot ON lot.id = s.lot_id
		LEFT JOIN public.item_serials srl ON srl.id = s.serial_id
		WHERE s.container_id = $1 AND s.item_id IS NOT NULL
		GROUP BY s.item_id, i.name, m.name, i.sku, i.barcode, s.lot_id, lot.name, s.serial_id, srl.name
		HAVING SUM(s.quantity) > 0
		ORDER BY i.name ASC, s.lot_id NULLS LAST, s.serial_id NULLS LAST`, id)
	if err != nil {
		return nil, fmt.Errorf("get container items for %d: %w", id, err)
	}
	defer iRows.Close()

	for iRows.Next() {
		var item model.StockItemEntry
		if err := iRows.Scan(&item.ItemID, &item.Name, &item.ManufacturerName, &item.SKU, &item.Barcode, &item.LotID, &item.LotName, &item.SerialID, &item.SerialName, &item.Quantity); err != nil {
			return nil, err
		}

		res.Items = append(res.Items, item)
	}

	if err = iRows.Err(); err != nil {
		return nil, err
	}

	return &res, nil
}

// GetCellDetails возвращает карточку ячейки с содержимым 1-го уровня (корневые контейнеры и штучные товары).
func (r *pgRepository) GetCellDetails(ctx context.Context, id int) (*model.CellDetails, error) {
	var res model.CellDetails

	err := r.conn.QueryRowContext(ctx, `
		SELECT c.id, c.name, c.whs_id, w.name, c.zone_id, z.name, z.type,
		       c.not_allowed_in, c.not_allowed_out, c.is_service
		FROM public.cells c
		JOIN public.warehouses w ON w.id = c.whs_id
		JOIN public.zones z ON z.id = c.zone_id
		WHERE c.id = $1`, id).Scan(
		&res.ID, &res.Name, &res.WhsID, &res.WhsName, &res.ZoneID, &res.ZoneName, &res.ZoneType,
		&res.NotAllowedIn, &res.NotAllowedOut, &res.IsService,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get cell %d: %w", id, err)
	}

	// Корневые контейнеры (parent_id = 0), стоящие в этой ячейке с остатком > 0
	res.Containers = make([]model.NestedContainerEntry, 0)

	cRows, err := r.conn.QueryContext(ctx, `
		SELECT cnt.id, cnt.name, cnt.type, cnt.depth,
		       (
		           SELECT COUNT(*)
		           FROM (
		               SELECT s2.item_id
		               FROM public.storage s2
		               WHERE s2.container_id = cnt.id AND s2.item_id IS NOT NULL
		               GROUP BY s2.item_id, s2.lot_id, s2.serial_id
		               HAVING SUM(s2.quantity) > 0
		           ) active_items
		       ) AS items_count,
		       (
		           SELECT COUNT(*)
		           FROM public.containers sub
		           WHERE sub.parent_id = cnt.id
		       ) AS child_containers_count
		FROM public.storage s
		JOIN public.containers cnt ON cnt.id = s.container_id
		WHERE s.zone_id = $1
		  AND s.cell_id = $2
		  AND s.item_id IS NULL
		  AND cnt.parent_id = 0
		GROUP BY cnt.id, cnt.name, cnt.type, cnt.depth
		HAVING SUM(s.quantity) > 0
		ORDER BY cnt.id ASC`, res.ZoneID, res.ID)
	if err != nil {
		return nil, fmt.Errorf("get cell containers %d: %w", id, err)
	}
	defer cRows.Close()

	for cRows.Next() {
		var child model.NestedContainerEntry
		if err := cRows.Scan(&child.ID, &child.Name, &child.Type, &child.Depth, &child.ItemsCount, &child.ChildContainersCount); err != nil {
			return nil, err
		}

		res.Containers = append(res.Containers, child)
	}

	if err = cRows.Err(); err != nil {
		return nil, err
	}

	// Штучные товары в ячейке без контейнера (container_id IS NULL)
	res.Items = make([]model.StockItemEntry, 0)

	iRows, err := r.conn.QueryContext(ctx, `
		SELECT s.item_id, i.name, m.name, i.sku, i.barcode, s.lot_id, lot.name, s.serial_id, srl.name, SUM(s.quantity) AS qty
		FROM public.storage s
		JOIN public.items i ON i.id = s.item_id
		LEFT JOIN public.manufacturers m ON m.id = i.manufacturer_id
		LEFT JOIN public.item_lots lot ON lot.id = s.lot_id
		LEFT JOIN public.item_serials srl ON srl.id = s.serial_id
		WHERE s.zone_id = $1
		  AND s.cell_id = $2
		  AND s.container_id IS NULL
		  AND s.item_id IS NOT NULL
		GROUP BY s.item_id, i.name, m.name, i.sku, i.barcode, s.lot_id, lot.name, s.serial_id, srl.name
		HAVING SUM(s.quantity) > 0
		ORDER BY i.name ASC, s.lot_id NULLS LAST, s.serial_id NULLS LAST`, res.ZoneID, res.ID)
	if err != nil {
		return nil, fmt.Errorf("get cell items %d: %w", id, err)
	}
	defer iRows.Close()

	for iRows.Next() {
		var item model.StockItemEntry
		if err := iRows.Scan(&item.ItemID, &item.Name, &item.ManufacturerName, &item.SKU, &item.Barcode, &item.LotID, &item.LotName, &item.SerialID, &item.SerialName, &item.Quantity); err != nil {
			return nil, err
		}

		res.Items = append(res.Items, item)
	}

	if err = iRows.Err(); err != nil {
		return nil, err
	}

	return &res, nil
}
