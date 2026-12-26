package v1

import (
	"fmt"
	"net/http"
	"strconv"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// getTopologyTree
// @Tags Topology
// @Summary дерево топологии склада (Зона -> Секция -> Проезд)
// @Description возвращает свёрнутую статистику ячеек по секциям и проездам для выбранного склада
// @Router /api/v1/topology/tree [get]
// @Param warehouse_id query int true "идентификатор склада"
// @Param zone_id query int false "опциональный фильтр по зоне"
// @Success 200 {object} wrapper.Data{data=dto.WarehouseTreeResponse} "дерево топологии склада"
func (h *ServiceHandler) getTopologyTree(w http.ResponseWriter, r *http.Request) (any, error) {
	whsID, err := getRequiredIntQueryParam(r, "warehouse_id")
	if err != nil {
		return nil, err
	}

	var zoneID int
	if rawZ := r.URL.Query().Get("zone_id"); rawZ != "" {
		zVal, err := strconv.Atoi(rawZ)
		if err != nil || zVal < 0 {
			return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid zone_id parameter"))
		}
		zoneID = zVal
	}

	zones, err := h.service.GetWarehouseTopologyTree(r.Context(), whsID, zoneID)
	if err != nil {
		return nil, err
	}

	res := &dto.WarehouseTreeResponse{
		WarehouseID: whsID,
		Zones:       make([]dto.ZoneTreeSummary, 0, len(zones)),
	}

	for _, z := range zones {
		zDTO := dto.ZoneTreeSummary{
			ZoneID:       z.ZoneID,
			ZoneName:     z.ZoneName,
			ZoneType:     z.ZoneType,
			IsSystem:     z.IsSystem,
			AllowCarry:   z.AllowCarry,
			CellsCount:   z.CellsCount,
			BlockedCount: z.BlockedCount,
			Sections:     make([]dto.SectionSummary, 0, len(z.Sections)),
		}
		for _, s := range z.Sections {
			sDTO := dto.SectionSummary{
				SectionID:    s.SectionID,
				CellsCount:   s.CellsCount,
				BlockedCount: s.BlockedCount,
				Passages:     make([]dto.PassageSummary, 0, len(s.Passages)),
			}
			for _, p := range s.Passages {
				sDTO.Passages = append(sDTO.Passages, dto.PassageSummary{
					PassageID:    p.PassageID,
					CellsCount:   p.CellsCount,
					BlockedCount: p.BlockedCount,
					ServiceCount: p.ServiceCount,
				})
			}
			zDTO.Sections = append(zDTO.Sections, sDTO)
		}
		res.Zones = append(res.Zones, zDTO)
	}

	return res, nil
}

func parseOptionalIntQuery(r *http.Request, name string) (*int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid %s parameter", name))
	}
	return &v, nil
}

// listTopologyCells
// @Tags Topology
// @Summary список ячеек по фильтрам топологии
// @Description возвращает ячейки по warehouse_id / zone_id с опциональными фильтрами section_id, passage_id и строкой поиска q
// @Router /api/v1/topology/cells [get]
// @Param warehouse_id query int false "идентификатор склада"
// @Param zone_id query int false "идентификатор зоны"
// @Param section_id query int false "фильтр по секции"
// @Param passage_id query int false "фильтр по проезду"
// @Param q query string false "поиск по коду ячейки"
// @Success 200 {object} wrapper.Data{data=dto.CellsResponse} "список ячеек"
func (h *ServiceHandler) listTopologyCells(w http.ResponseWriter, r *http.Request) (any, error) {
	whsPtr, err := parseOptionalIntQuery(r, "warehouse_id")
	if err != nil {
		return nil, err
	}
	zonePtr, err := parseOptionalIntQuery(r, "zone_id")
	if err != nil {
		return nil, err
	}
	sectionID, err := parseOptionalIntQuery(r, "section_id")
	if err != nil {
		return nil, err
	}
	passageID, err := parseOptionalIntQuery(r, "passage_id")
	if err != nil {
		return nil, err
	}

	var whsID, zoneID int
	if whsPtr != nil {
		whsID = *whsPtr
	}
	if zonePtr != nil {
		zoneID = *zonePtr
	}
	if whsID <= 0 && zoneID <= 0 {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("warehouse_id or zone_id is required"))
	}

	res, err := h.service.ListCellsFiltered(r.Context(), model.ListCellsFilter{
		WarehouseID: whsID,
		ZoneID:      zoneID,
		SectionID:   sectionID,
		PassageID:   passageID,
		Query:       r.URL.Query().Get("q"),
	})
	if err != nil {
		return nil, err
	}

	return cellsToDTO(res), nil
}
