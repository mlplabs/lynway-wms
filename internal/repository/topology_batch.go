package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// UpsertGeneratedCells создаёт или обновляет ячейки по списку развёрнутых координат в рамках транзакции.
func (r *pgRepository) UpsertGeneratedCells(
	ctx context.Context,
	p model.GenerateCellsParams,
	coords []model.CellCoord,
	userID *int,
) (model.GenerateCellsResult, error) {
	var res model.GenerateCellsResult

	for _, c := range coords {
		var existingID int
		err := r.conn.QueryRowContext(ctx, `
			SELECT id
			FROM cells
			WHERE zone_id = $1
			  AND is_service = false
			  AND section_id IS NOT DISTINCT FROM $2
			  AND passage_id IS NOT DISTINCT FROM $3
			  AND rack_id    IS NOT DISTINCT FROM $4
			  AND floor      IS NOT DISTINCT FROM $5
			  AND number     IS NOT DISTINCT FROM $6
			LIMIT 1
		`, p.ZoneID, c.Section, c.Passage, c.Rack, c.Floor, c.Number).Scan(&existingID)

		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return res, fmt.Errorf("check existing cell %s: %w", c.Name, err)
		}

		exists := err == nil

		switch p.Mode {
		case "create_only":
			if exists {
				res.Skipped++
				continue
			}

			if err := r.insertGeneratedCell(ctx, p, c, userID); err != nil {
				return res, err
			}

			res.Created++

		case "update_only":
			if !exists {
				res.Skipped++
				continue
			}

			if err := r.updateGeneratedCell(ctx, existingID, p, userID); err != nil {
				return res, err
			}

			res.Updated++

		default: // "upsert"
			if exists {
				if err := r.updateGeneratedCell(ctx, existingID, p, userID); err != nil {
					return res, err
				}

				res.Updated++
			} else {
				if err := r.insertGeneratedCell(ctx, p, c, userID); err != nil {
					return res, err
				}

				res.Created++
			}
		}
	}

	return res, nil
}

func (r *pgRepository) insertGeneratedCell(ctx context.Context, p model.GenerateCellsParams, c model.CellCoord, userID *int) error {
	_, err := r.conn.ExecContext(ctx, `
		INSERT INTO cells (
			whs_id, zone_id, name,
			section_id, passage_id, rack_id, floor, number,
			is_service, not_allowed_in, not_allowed_out,
			sz_length, sz_width, sz_height, sz_volume, sz_weight,
			is_size_free, is_weight_free, created_by
		)
		VALUES (
			$1, $2, $3,
			$4, $5, $6, $7, $8,
			false, false, false,
			COALESCE($9, 0), COALESCE($10, 0), COALESCE($11, 0), COALESCE($12, 0), COALESCE($13, 0),
			COALESCE($14, false), COALESCE($15, false), $16
		)
	`,
		p.WhsID, p.ZoneID, c.Name,
		c.Section, c.Passage, c.Rack, c.Floor, c.Number,
		p.SzLength, p.SzWidth, p.SzHeight, p.SzVolume, p.SzWeight,
		p.IsSizeFree, p.IsWeightFree, userID,
	)
	if err != nil {
		return fmt.Errorf("insert cell %s: %w", c.Name, err)
	}
	return nil
}

func (r *pgRepository) updateGeneratedCell(ctx context.Context, cellID int, p model.GenerateCellsParams, userID *int) error {
	_, err := r.conn.ExecContext(ctx, `
		UPDATE cells
		SET sz_length      = COALESCE($1, sz_length),
		    sz_width       = COALESCE($2, sz_width),
		    sz_height      = COALESCE($3, sz_height),
		    sz_volume      = COALESCE($4, sz_volume),
		    sz_weight      = COALESCE($5, sz_weight),
		    is_size_free   = COALESCE($6, is_size_free),
		    is_weight_free = COALESCE($7, is_weight_free),
		    updated_by     = $8
		WHERE id = $9
	`,
		p.SzLength, p.SzWidth, p.SzHeight, p.SzVolume, p.SzWeight,
		p.IsSizeFree, p.IsWeightFree, userID, cellID,
	)
	if err != nil {
		return fmt.Errorf("update cell %d: %w", cellID, err)
	}
	return nil
}

// FindCellIDsByAxes возвращает ID существующих неслужебных ячеек зоны, попадающих в 5-мерный фильтр осей и чётность.
func (r *pgRepository) FindCellIDsByAxes(ctx context.Context, zoneID int, axes model.CellAxes) ([]int, error) {
	const q = `
		SELECT id
		FROM cells
		WHERE zone_id = $1
		  AND is_service = false
		  AND section_id BETWEEN $2 AND $3
		  AND ($4 = 'all' OR ($4 = 'even' AND section_id % 2 = 0) OR ($4 = 'odd' AND section_id % 2 <> 0))
		  AND passage_id BETWEEN $5 AND $6
		  AND ($7 = 'all' OR ($7 = 'even' AND passage_id % 2 = 0) OR ($7 = 'odd' AND passage_id % 2 <> 0))
		  AND rack_id BETWEEN $8 AND $9
		  AND ($10 = 'all' OR ($10 = 'even' AND rack_id % 2 = 0) OR ($10 = 'odd' AND rack_id % 2 <> 0))
		  AND floor BETWEEN $11 AND $12
		  AND ($13 = 'all' OR ($13 = 'even' AND floor % 2 = 0) OR ($13 = 'odd' AND floor % 2 <> 0))
		  AND number BETWEEN $14 AND $15
		  AND ($16 = 'all' OR ($16 = 'even' AND number % 2 = 0) OR ($16 = 'odd' AND number % 2 <> 0))
		ORDER BY section_id ASC, passage_id ASC, rack_id ASC, floor ASC, number ASC, id ASC
	`

	rows, err := r.conn.QueryContext(ctx, q,
		zoneID,
		axes.Section.From, axes.Section.To, normalizeParity(axes.Section.Parity),
		axes.Passage.From, axes.Passage.To, normalizeParity(axes.Passage.Parity),
		axes.Rack.From, axes.Rack.To, normalizeParity(axes.Rack.Parity),
		axes.Floor.From, axes.Floor.To, normalizeParity(axes.Floor.Parity),
		axes.Number.From, axes.Number.To, normalizeParity(axes.Number.Parity),
	)
	if err != nil {
		return nil, fmt.Errorf("find cells by axes: %w", err)
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// DeleteEmptyCells проверяет, что ни в одной из ячеек нет остатков в storage, и удаляет их.
func (r *pgRepository) DeleteEmptyCells(ctx context.Context, cellIDs []int) (int, error) {
	if len(cellIDs) == 0 {
		return 0, nil
	}

	var busyCellName string
	err := r.conn.QueryRowContext(ctx, `
		SELECT c.name
		FROM storage s
		JOIN cells c ON c.id = s.cell_id
		WHERE s.cell_id = ANY($1)
		GROUP BY c.id, c.name, s.item_id, s.container_id, s.lot_id, s.serial_id
		HAVING SUM(s.quantity) > 0
		LIMIT 1
	`, pq.Array(cellIDs)).Scan(&busyCellName)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, fmt.Errorf("check non-empty cells: %w", err)
	}
	if err == nil {
		return 0, fmt.Errorf("%w: cell %s", model.ErrCellNotEmpty, busyCellName)
	}

	res, err := r.conn.ExecContext(ctx, `
		DELETE FROM cells
		WHERE id = ANY($1) AND is_service = false
	`, pq.Array(cellIDs))
	if err != nil {
		return 0, fmt.Errorf("delete cells: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	return int(affected), nil
}

func normalizeParity(p string) string {
	if p == "even" || p == "odd" {
		return p
	}
	return "all"
}

func (r *pgRepository) UpdateCell(ctx context.Context, id int, req dto.UpdateCellRequest, updatedBy *int) (*model.Cell, error) {
	var c model.Cell
	err := r.conn.QueryRowContext(ctx, `
		UPDATE cells
		SET name            = COALESCE(NULLIF(TRIM($1), ''), name),
		    not_allowed_in  = COALESCE($2, not_allowed_in),
		    not_allowed_out = COALESCE($3, not_allowed_out),
		    is_service      = COALESCE($4, is_service),
		    sz_length       = COALESCE($5, sz_length),
		    sz_width        = COALESCE($6, sz_width),
		    sz_height       = COALESCE($7, sz_height),
		    sz_volume       = COALESCE($8, sz_volume),
		    sz_weight       = COALESCE($9, sz_weight),
		    is_size_free    = COALESCE($10, is_size_free),
		    is_weight_free  = COALESCE($11, is_weight_free),
		    updated_by      = $12
		WHERE id = $13
		RETURNING id, name, whs_id, zone_id, passage_id, rack_id, section_id, floor, number,
		          is_service, is_size_free, is_weight_free, not_allowed_in, not_allowed_out
	`,
		req.Name,
		req.NotAllowedIn, req.NotAllowedOut, req.IsService,
		req.SzLength, req.SzWidth, req.SzHeight, req.SzVolume, req.SzWeight,
		req.IsSizeFree, req.IsWeightFree,
		updatedBy, id,
	).Scan(
		&c.ID, &c.Name, &c.WhsID, &c.ZoneID,
		&c.PassageID, &c.RackID, &c.SectionID, &c.Floor, &c.Number,
		&c.IsService, &c.IsSizeFree, &c.IsWeightFree,
		&c.NotAllowedIn, &c.NotAllowedOut,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update cell %d: %w", id, err)
	}
	return &c, nil
}
