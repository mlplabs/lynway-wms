package v1

import (
	"fmt"
	"net/http"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// scan
// @Tags Scan
// @Summary универсальный резолв скана (QR ячейки, QR контейнера, ШК/SKU товара)
// @Description Поддерживает `wms://cel/{id}`, `wms://cnt/{id}`, `wms://itm/{id}` и поиск по `barcode` / `sku` с выводом 1 уровня вложенности.
// @Router /api/v1/scan [get]
// @Param code query string true "отсканированный код или QR"
// @Success 200 {object} wrapper.Data{data=dto.ScanResponse} "результат сканирования"
func (h *ServiceHandler) scan(w http.ResponseWriter, r *http.Request) (any, error) {
	code := strings.TrimSpace(r.URL.Query().Get("code"))
	if code == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("query param 'code' is required"))
	}

	res, err := h.service.Scan(r.Context(), code)
	if err != nil {
		return nil, err
	}

	return scanResultToDTO(res), nil
}

// getItemDetails
// @Tags Catalog
// @Summary возвращает карточку товара с остатками по локациям
// @Router /api/v1/items/{id}/details [get]
// @Param id path int true "идентификатор номенклатуры"
// @Success 200 {object} wrapper.Data{data=dto.ItemDetailsResponse} "карточчка товара с остатками"
func (h *ServiceHandler) getItemDetails(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	details, err := h.service.GetItemDetails(r.Context(), id)
	if err != nil {
		return nil, err
	}

	return itemDetailsToDTO(details), nil
}

// getContainerById
// @Tags Storage
// @Summary детальный просмотр / рентген содержимого контейнера (1 уровень вложенности)
// @Router /api/v1/containers/{id} [get]
// @Param id path int true "идентификатор контейнера"
// @Success 200 {object} wrapper.Data{data=dto.ContainerDetailsResponse} "содержимое контейнера"
func (h *ServiceHandler) getContainerById(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	details, err := h.service.GetContainerDetails(r.Context(), id)
	if err != nil {
		return nil, err
	}

	return containerDetailsToDTO(details), nil
}

// getCellById
// @Tags Topology
// @Summary детальный просмотр содержимого ячейки (1 уровень вложенности)
// @Router /api/v1/cells/{id} [get]
// @Param id path int true "идентификатор ячейки"
// @Success 200 {object} wrapper.Data{data=dto.CellDetailsResponse} "содержимое ячейки"
func (h *ServiceHandler) getCellById(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	details, err := h.service.GetCellDetails(r.Context(), id)
	if err != nil {
		return nil, err
	}

	return cellDetailsToDTO(details), nil
}

func itemDetailsToDTO(in *model.ItemDetails) *dto.ItemDetailsResponse {
	if in == nil {
		return nil
	}

	locs := make([]dto.ItemStockLocation, 0, len(in.Locations))
	for _, l := range in.Locations {
		locs = append(locs, dto.ItemStockLocation{
			WhsID:         l.WhsID,
			WhsName:       l.WhsName,
			ZoneID:        l.ZoneID,
			ZoneName:      l.ZoneName,
			ZoneType:      l.ZoneType,
			CellID:        l.CellID,
			CellName:      l.CellName,
			ContainerID:   l.ContainerID,
			ContainerName: l.ContainerName,
			LotID:         l.LotID,
			LotName:       l.LotName,
			SerialID:      l.SerialID,
			SerialName:    l.SerialName,
			Quantity:      l.Quantity,
		})
	}

	resp := &dto.ItemDetailsResponse{
		ItemResponse:   *itemToDTO(&in.Item),
		TotalAvailable: in.TotalAvailable,
		Locations:      locs,
		Tags:           in.Tags,
		Images:         make([]dto.ItemImageDTO, 0, len(in.Images)),
	}

	for i := range in.Images {
		resp.Images = append(resp.Images, dto.ItemImageDTO{
			ID:        in.Images[i].ID,
			URL:       in.Images[i].URL,
			SortOrder: in.Images[i].SortOrder,
		})
	}

	return resp
}

func containerDetailsToDTO(in *model.ContainerDetails) *dto.ContainerDetailsResponse {
	if in == nil {
		return nil
	}

	res := &dto.ContainerDetailsResponse{
		ID:         in.ID,
		Name:       in.Name,
		Type:       in.Type,
		ParentID:   in.ParentID,
		RootID:     in.RootID,
		Depth:      in.Depth,
		Containers: nestedContainersToDTO(in.Containers),
		Items:      stockItemsToDTO(in.Items),
	}

	if in.Location != nil {
		res.Location = &dto.ContainerLocationInfo{
			WhsID:      in.Location.WhsID,
			WhsName:    in.Location.WhsName,
			ZoneID:     in.Location.ZoneID,
			ZoneName:   in.Location.ZoneName,
			ZoneType:   in.Location.ZoneType,
			CellID:     in.Location.CellID,
			CellName:   in.Location.CellName,
			ParentID:   in.Location.ParentID,
			ParentName: in.Location.ParentName,
		}
	}

	return res
}

func cellDetailsToDTO(in *model.CellDetails) *dto.CellDetailsResponse {
	if in == nil {
		return nil
	}

	return &dto.CellDetailsResponse{
		ID:            in.ID,
		Name:          in.Name,
		WhsID:         in.WhsID,
		WhsName:       in.WhsName,
		ZoneID:        in.ZoneID,
		ZoneName:      in.ZoneName,
		ZoneType:      in.ZoneType,
		NotAllowedIn:  in.NotAllowedIn,
		NotAllowedOut: in.NotAllowedOut,
		IsService:     in.IsService,
		Containers:    nestedContainersToDTO(in.Containers),
		Items:         stockItemsToDTO(in.Items),
	}
}

func scanResultToDTO(in *model.ScanResult) *dto.ScanResponse {
	if in == nil {
		return nil
	}

	res := &dto.ScanResponse{
		Type:      dto.ScanEntityType(in.Type),
		Item:      itemDetailsToDTO(in.Item),
		Container: containerDetailsToDTO(in.Container),
		Cell:      cellDetailsToDTO(in.Cell),
	}

	if len(in.Items) > 0 {
		res.Items = make([]dto.ItemDetailsResponse, 0, len(in.Items))
		for i := range in.Items {
			res.Items = append(res.Items, *itemDetailsToDTO(&in.Items[i]))
		}
	}

	return res
}

func nestedContainersToDTO(in []model.NestedContainerEntry) []dto.NestedContainerEntry {
	out := make([]dto.NestedContainerEntry, 0, len(in))
	for _, c := range in {
		out = append(out, dto.NestedContainerEntry{
			ID:                   c.ID,
			Name:                 c.Name,
			Type:                 c.Type,
			Depth:                c.Depth,
			ItemsCount:           c.ItemsCount,
			ChildContainersCount: c.ChildContainersCount,
		})
	}

	return out
}

func stockItemsToDTO(in []model.StockItemEntry) []dto.StockItemEntry {
	out := make([]dto.StockItemEntry, 0, len(in))
	for _, it := range in {
		out = append(out, dto.StockItemEntry{
			ItemID:           it.ItemID,
			Name:             it.Name,
			ManufacturerName: it.ManufacturerName,
			SKU:              it.SKU,
			Barcode:          it.Barcode,
			LotID:            it.LotID,
			LotName:          it.LotName,
			SerialID:         it.SerialID,
			SerialName:       it.SerialName,
			Quantity:         it.Quantity,
		})
	}

	return out
}
