package v1

import (
	"fmt"
	"net/http"
	"strconv"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// listWarehouses
// @Tags Topology
// @Summary список складов
// @Router /api/v1/warehouses [get]
// @Success 200 {object} wrapper.Data{data=dto.WarehousesResponse} "список складов"
func (h *ServiceHandler) listWarehouses(w http.ResponseWriter, r *http.Request) (any, error) {
	res, err := h.service.ListWarehouses(r.Context())
	if err != nil {
		return nil, err
	}

	return warehousesToDTO(res), nil
}

// updateWarehouse
// @Tags Topology
// @Summary обновляет данные (название) склада
// @Router /api/v1/warehouses/{id} [patch]
// @Param id path int true "идентификатор склада"
// @Param request body dto.UpdateWarehouseRequest true "данные склада"
// @Success 200 {object} wrapper.Data{data=dto.WarehouseResponse} "обновленный склад"
func (h *ServiceHandler) updateWarehouse(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	req, err := getUpdateWarehouseRequest(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.RenameWarehouse(r.Context(), id, req.Name)
	if err != nil {
		return nil, err
	}

	return warehouseToDTO(res), nil
}

func warehouseToDTO(in *model.Warehouse) *dto.WarehouseResponse {
	if in == nil {
		return nil
	}
	return &dto.WarehouseResponse{
		ID:   in.ID,
		Name: in.Name,
	}
}

// listZones
// @Tags Topology
// @Summary список зон склада
// @Description возвращает зоны выбранного склада с флагом адресности (`has_cells`) и доступности корзин (`allow_carry`)
// @Router /api/v1/zones [get]
// @Param warehouse_id query int true "идентификатор склада"
// @Success 200 {object} wrapper.Data{data=dto.ZonesResponse} "список зон"
func (h *ServiceHandler) listZones(w http.ResponseWriter, r *http.Request) (any, error) {
	warehouseID, err := getRequiredIntQueryParam(r, "warehouse_id")
	if err != nil {
		return nil, err
	}

	res, err := h.service.ListZonesByWarehouse(r.Context(), warehouseID)
	if err != nil {
		return nil, err
	}

	return zonesToDTO(res), nil
}

// listCells
// @Tags Topology
// @Summary список ячеек зоны
// @Description возвращает рабочие ячейки зоны в порядке маршрута обхода (`section_id, passage_id, rack_id, floor, number, name, id`)
// @Router /api/v1/cells [get]
// @Param zone_id query int true "идентификатор зоны"
// @Success 200 {object} wrapper.Data{data=dto.CellsResponse} "список ячеек"
func (h *ServiceHandler) listCells(w http.ResponseWriter, r *http.Request) (any, error) {
	zoneID, err := getRequiredIntQueryParam(r, "zone_id")
	if err != nil {
		return nil, err
	}

	res, err := h.service.ListCellsByZone(r.Context(), zoneID)
	if err != nil {
		return nil, err
	}

	return cellsToDTO(res), nil
}

func getRequiredIntQueryParam(r *http.Request, name string) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("query parameter %q is required", name))
	}

	val, err := strconv.Atoi(raw)
	if err != nil || val <= 0 {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("query parameter %q must be a positive integer", name))
	}

	return val, nil
}

func warehousesToDTO(in []model.Warehouse) *dto.WarehousesResponse {
	res := make(dto.WarehousesResponse, 0, len(in))
	for _, w := range in {
		res = append(res, dto.WarehouseResponse{
			ID:   w.ID,
			Name: w.Name,
		})
	}

	return &res
}

func zonesToDTO(in []model.Zone) *dto.ZonesResponse {
	res := make(dto.ZonesResponse, 0, len(in))
	for _, z := range in {
		res = append(res, dto.ZoneResponse{
			ID:          z.ID,
			Name:        z.Name,
			Type:        z.Type,
			IsSystem:    z.IsSystem,
			WarehouseID: z.WarehouseID,
			HasCells:    z.HasCells,
			AllowCarry:  z.AllowCarry,
		})
	}

	return &res
}

func cellsToDTO(in []model.Cell) *dto.CellsResponse {
	res := make(dto.CellsResponse, 0, len(in))
	for _, c := range in {
		res = append(res, dto.CellResponse{
			ID:            c.ID,
			Name:          c.Name,
			WhsID:         c.WhsID,
			ZoneID:        c.ZoneID,
			PassageID:     c.PassageID,
			RackID:        c.RackID,
			SectionID:     c.SectionID,
			Floor:         c.Floor,
			Number:        c.Number,
			NotAllowedIn:  c.NotAllowedIn,
			NotAllowedOut: c.NotAllowedOut,
			IsService:     c.IsService,
			IsSizeFree:    c.IsSizeFree,
			IsWeightFree:  c.IsWeightFree,
		})
	}

	return &res
}
