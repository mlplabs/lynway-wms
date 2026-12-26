package v1

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func axesToModel(in dto.CellAxes) model.CellAxes {
	return model.CellAxes{
		Section: model.AxisRange{From: in.Section.From, To: in.Section.To, Parity: in.Section.Parity},
		Passage: model.AxisRange{From: in.Passage.From, To: in.Passage.To, Parity: in.Passage.Parity},
		Rack:    model.AxisRange{From: in.Rack.From, To: in.Rack.To, Parity: in.Rack.Parity},
		Floor:   model.AxisRange{From: in.Floor.From, To: in.Floor.To, Parity: in.Floor.Parity},
		Number:  model.AxisRange{From: in.Number.From, To: in.Number.To, Parity: in.Number.Parity},
	}
}

// generateCells
// @Tags Topology
// @Summary генерация или массовое обновление ячеек по диапазону осей
// @Router /api/v1/cells/generate [post]
// @Param request body dto.GenerateCellsRequest true "параметры генерации ячеек"
// @Success 200 {object} wrapper.Data{data=dto.GenerateCellsResponse} "результат генерации"
func (h *ServiceHandler) generateCells(w http.ResponseWriter, r *http.Request) (any, error) {
	var req dto.GenerateCellsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}

	res, err := h.service.GenerateCells(r.Context(), model.GenerateCellsParams{
		WhsID:        req.WhsID,
		ZoneID:       req.ZoneID,
		Axes:         axesToModel(req.Axes),
		Mode:         req.Mode,
		SzLength:     req.SzLength,
		SzWidth:      req.SzWidth,
		SzHeight:     req.SzHeight,
		SzVolume:     req.SzVolume,
		SzWeight:     req.SzWeight,
		IsSizeFree:   req.IsSizeFree,
		IsWeightFree: req.IsWeightFree,
	})
	if err != nil {
		return nil, mapTopologyBatchError(err)
	}

	return &dto.GenerateCellsResponse{
		Created: res.Created,
		Updated: res.Updated,
		Skipped: res.Skipped,
	}, nil
}

// batchPrintCellsByAxes
// @Tags Topology
// @Summary массовая печать этикеток ячеек по диапазону осей
// @Router /api/v1/cells/batch-print [post]
// @Param request body dto.BatchPrintCellsByAxesRequest true "параметры печати"
// @Success 200 {object} wrapper.Data{data=dto.BatchPrintCellsResponse} "задание печати"
func (h *ServiceHandler) batchPrintCellsByAxes(w http.ResponseWriter, r *http.Request) (any, error) {
	var req dto.BatchPrintCellsByAxesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}

	res, err := h.service.BatchPrintCellsByAxes(r.Context(), req.WhsID, req.ZoneID, req.PrinterID, axesToModel(req.Axes))
	if err != nil {
		return nil, mapTopologyBatchError(err)
	}

	return &dto.BatchPrintCellsResponse{
		JobID:      res.JobID,
		CellsCount: res.CellsCount,
	}, nil
}

// batchDeleteCellsByAxes
// @Tags Topology
// @Summary массовое удаление ячеек по диапазону осей
// @Router /api/v1/cells/batch-delete-axes [post]
// @Param request body dto.BatchDeleteCellsByAxesRequest true "диапазон осей для удаления"
// @Success 200 {object} wrapper.Data{data=dto.BatchDeleteCellsResponse} "количество удалённых ячеек"
func (h *ServiceHandler) batchDeleteCellsByAxes(w http.ResponseWriter, r *http.Request) (any, error) {
	var req dto.BatchDeleteCellsByAxesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}

	deleted, err := h.service.BatchDeleteCellsByAxes(r.Context(), req.WhsID, req.ZoneID, axesToModel(req.Axes))
	if err != nil {
		return nil, mapTopologyBatchError(err)
	}

	return &dto.BatchDeleteCellsResponse{Deleted: deleted}, nil
}

// batchDeleteCells
// @Tags Topology
// @Summary массовое удаление ячеек по списку ID
// @Router /api/v1/cells/batch-delete [post]
// @Param request body dto.BatchDeleteCellsRequest true "список ID ячеек"
// @Success 200 {object} wrapper.Data{data=dto.BatchDeleteCellsResponse} "количество удалённых ячеек"
func (h *ServiceHandler) batchDeleteCells(w http.ResponseWriter, r *http.Request) (any, error) {
	var req dto.BatchDeleteCellsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}

	deleted, err := h.service.BatchDeleteCells(r.Context(), req.CellIDs)
	if err != nil {
		return nil, mapTopologyBatchError(err)
	}

	return &dto.BatchDeleteCellsResponse{Deleted: deleted}, nil
}

func mapTopologyBatchError(err error) error {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return pkgErr.NewErrorNoRows(err)
	case errors.Is(err, model.ErrInvalidMovement),
		errors.Is(err, model.ErrZoneWhsMismatch),
		errors.Is(err, model.ErrInvalidAxesRange),
		errors.Is(err, model.ErrBatchLimitExceeded),
		errors.Is(err, model.ErrNoCellsInRange):
		return pkgErr.NewBadRequest(err)
	case errors.Is(err, model.ErrCellNotEmpty):
		return newConflict("CELL_NOT_EMPTY", err)
	default:
		return err
	}
}

// updateCell
// @Tags Topology
// @Summary обновление параметров и названия ячейки
// @Router /api/v1/cells/{id} [patch]
// @Param id path int true "ID ячейки"
// @Param request body dto.UpdateCellRequest true "параметры ячейки"
// @Success 200 {object} wrapper.Data{data=dto.CellResponse} "обновлённая ячейка"
func (h *ServiceHandler) updateCell(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	var req dto.UpdateCellRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, pkgErr.NewBadRequest(errors.New("cell name cannot be empty"))
	}

	cell, err := h.service.UpdateCell(r.Context(), id, req)
	if err != nil {
		return nil, mapTopologyBatchError(err)
	}

	return cellToDTO(cell), nil
}

func cellToDTO(in *model.Cell) *dto.CellResponse {
	if in == nil {
		return nil
	}
	return &dto.CellResponse{
		ID:            in.ID,
		Name:          in.Name,
		WhsID:         in.WhsID,
		ZoneID:        in.ZoneID,
		PassageID:     in.PassageID,
		RackID:        in.RackID,
		SectionID:     in.SectionID,
		Floor:         in.Floor,
		Number:        in.Number,
		SzLength:      0,
		SzWidth:       0,
		SzHeight:      0,
		SzVolume:      0,
		SzWeight:      0,
		IsSizeFree:    in.IsSizeFree,
		IsWeightFree:  in.IsWeightFree,
		IsService:     in.IsService,
		NotAllowedIn:  in.NotAllowedIn,
		NotAllowedOut: in.NotAllowedOut,
	}
}
