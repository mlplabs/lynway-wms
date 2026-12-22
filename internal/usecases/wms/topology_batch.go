package wms

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

const MaxBatchCellsLimit = 10000

func (s *Service) GenerateCells(ctx context.Context, p model.GenerateCellsParams) (model.GenerateCellsResult, error) {
	var empty model.GenerateCellsResult

	if p.WhsID <= 0 || p.ZoneID <= 0 {
		return empty, model.ErrInvalidMovement
	}

	switch p.Mode {
	case "", "create_only", "upsert", "update_only":
		if p.Mode == "" {
			p.Mode = "create_only"
		}
	default:
		return empty, fmt.Errorf("%w: invalid mode %q", model.ErrInvalidAxesRange, p.Mode)
	}

	coords, err := expandCellAxes(p.Axes, MaxBatchCellsLimit)
	if err != nil {
		return empty, err
	}

	userID := model.UserIdPtrFromContext(ctx)
	var res model.GenerateCellsResult

	err = s.whs.WithinTx(ctx, func(txRepo repository.PgRepository) error {
		zMeta, err := txRepo.GetZoneMeta(ctx, p.ZoneID)
		if err != nil {
			return err
		}
		if zMeta.WhsID != p.WhsID {
			return model.ErrZoneWhsMismatch
		}

		res, err = txRepo.UpsertGeneratedCells(ctx, p, coords, userID)
		return err
	})
	if err != nil {
		return empty, err
	}

	return res, nil
}

func (s *Service) BatchPrintCellsByAxes(
	ctx context.Context,
	whsID, zoneID, printerID int,
	axes model.CellAxes,
) (model.BatchPrintCellsResult, error) {
	var empty model.BatchPrintCellsResult

	if whsID <= 0 || zoneID <= 0 || printerID <= 0 {
		return empty, model.ErrInvalidMovement
	}
	if err := validateAxesRanges(axes); err != nil {
		return empty, err
	}

	zMeta, err := s.whs.GetZoneMeta(ctx, zoneID)
	if err != nil {
		return empty, err
	}
	if zMeta.WhsID != whsID {
		return empty, model.ErrZoneWhsMismatch
	}

	cellIDs, err := s.whs.FindCellIDsByAxes(ctx, zoneID, axes)
	if err != nil {
		return empty, err
	}
	if len(cellIDs) == 0 {
		return empty, model.ErrNoCellsInRange
	}

	jobID, err := s.print.EnqueuePrintJobs(
		ctx,
		printerID,
		int(dto.PrintTaskTypeLabel),
		int(dto.EntityTypeIdTypeCell),
		cellIDs,
		model.UserIdPtrFromContext(ctx),
	)
	if err != nil {
		return empty, err
	}

	return model.BatchPrintCellsResult{
		JobID:      jobID,
		CellsCount: len(cellIDs),
	}, nil
}

func (s *Service) BatchDeleteCellsByAxes(ctx context.Context, whsID, zoneID int, axes model.CellAxes) (int, error) {
	if whsID <= 0 || zoneID <= 0 {
		return 0, model.ErrInvalidMovement
	}
	if err := validateAxesRanges(axes); err != nil {
		return 0, err
	}

	var deleted int
	err := s.whs.WithinTx(ctx, func(txRepo repository.PgRepository) error {
		zMeta, err := txRepo.GetZoneMeta(ctx, zoneID)
		if err != nil {
			return err
		}
		if zMeta.WhsID != whsID {
			return model.ErrZoneWhsMismatch
		}

		cellIDs, err := txRepo.FindCellIDsByAxes(ctx, zoneID, axes)
		if err != nil {
			return err
		}
		if len(cellIDs) == 0 {
			return model.ErrNoCellsInRange
		}

		deleted, err = txRepo.DeleteEmptyCells(ctx, cellIDs)
		return err
	})
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

func (s *Service) BatchDeleteCells(ctx context.Context, cellIDs []int) (int, error) {
	if len(cellIDs) == 0 {
		return 0, model.ErrInvalidMovement
	}

	var deleted int
	err := s.whs.WithinTx(ctx, func(txRepo repository.PgRepository) error {
		var err error
		deleted, err = txRepo.DeleteEmptyCells(ctx, cellIDs)
		return err
	})
	if err != nil {
		return 0, err
	}

	return deleted, nil
}

func validateAxesRanges(axes model.CellAxes) error {
	list := []model.AxisRange{axes.Section, axes.Passage, axes.Rack, axes.Floor, axes.Number}
	for _, a := range list {
		if a.From < 0 || a.To < a.From {
			return model.ErrInvalidAxesRange
		}
		if a.Parity != "" && a.Parity != "all" && a.Parity != "even" && a.Parity != "odd" {
			return fmt.Errorf("%w: invalid parity %q", model.ErrInvalidAxesRange, a.Parity)
		}
	}
	return nil
}

func expandAxisValues(a model.AxisRange) []int {
	vals := make([]int, 0, a.To-a.From+1)
	for v := a.From; v <= a.To; v++ {
		if a.Parity == "even" && v%2 != 0 {
			continue
		}
		if a.Parity == "odd" && v%2 == 0 {
			continue
		}
		vals = append(vals, v)
	}
	return vals
}

func expandCellAxes(axes model.CellAxes, maxLimit int) ([]model.CellCoord, error) {
	if err := validateAxesRanges(axes); err != nil {
		return nil, err
	}

	sections := expandAxisValues(axes.Section)
	passages := expandAxisValues(axes.Passage)
	racks := expandAxisValues(axes.Rack)
	floors := expandAxisValues(axes.Floor)
	numbers := expandAxisValues(axes.Number)

	total := len(sections) * len(passages) * len(racks) * len(floors) * len(numbers)
	if total == 0 {
		return nil, model.ErrInvalidAxesRange
	}
	if total > maxLimit {
		return nil, fmt.Errorf("%w: %d > %d", model.ErrBatchLimitExceeded, total, maxLimit)
	}

	coords := make([]model.CellCoord, 0, total)
	for _, sec := range sections {
		for _, pas := range passages {
			for _, rck := range racks {
				for _, flr := range floors {
					for _, num := range numbers {
						coords = append(coords, model.CellCoord{
							Section: sec,
							Passage: pas,
							Rack:    rck,
							Floor:   flr,
							Number:  num,
							Name:    fmt.Sprintf("%02d-%02d-%02d-%02d-%02d", sec, pas, rck, flr, num),
						})
					}
				}
			}
		}
	}
	return coords, nil
}

func formatCellName(tmpl string, sec, pas, rck, flr, num int) string {
	if tmpl == "" {
		return fmt.Sprintf("%02d-%02d-%02d-%02d-%02d", sec, pas, rck, flr, num)
	}
	if strings.Contains(tmpl, "{") {
		r := strings.NewReplacer(
			"{section}", fmt.Sprintf("%02d", sec),
			"{passage}", fmt.Sprintf("%02d", pas),
			"{rack}", fmt.Sprintf("%02d", rck),
			"{floor}", fmt.Sprintf("%02d", flr),
			"{number}", fmt.Sprintf("%02d", num),
			"{section:d}", strconv.Itoa(sec),
			"{passage:d}", strconv.Itoa(pas),
			"{rack:d}", strconv.Itoa(rck),
			"{floor:d}", strconv.Itoa(flr),
			"{number:d}", strconv.Itoa(num),
		)
		return r.Replace(tmpl)
	}
	return fmt.Sprintf(tmpl, sec, pas, rck, flr, num)
}

func (s *Service) UpdateCell(ctx context.Context, id int, req dto.UpdateCellRequest) (*dbo.Cell, error) {
	if id <= 0 {
		return nil, model.ErrInvalidMovement
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return nil, ErrEmptyName
		}
		req.Name = &trimmed
	}

	return s.whs.UpdateCell(ctx, id, req, model.UserIdPtrFromContext(ctx))
}
