package v1

import (
	"net/http"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// listBalances
// @Tags Storage
// @Summary список складских остатков (товары и пустая тара)
// @Description Возвращает агрегированные положительные остатки по локациям, контейнерам и номенклатуре с курсорной пагинацией. Поддерживает 3 случая хранения: штучный товар, товар в таре и пустой контейнер.
// @Router /api/v1/balances [get]
// @Param q query string false "Поиск по названию товара, SKU, ШК, ячейке, таре, партии или серии"
// @Param warehouse_id query int false "Фильтр по ID склада"
// @Param zone_id query int false "Фильтр по ID зоны"
// @Param cell_id query int false "Фильтр по ID ячейки"
// @Param container_id query int false "Фильтр по ID контейнера"
// @Param item_id query int false "Фильтр по ID товара"
// @Param row_type query string false "Тип строки: item (товары) или empty_container (пустая тара)"
// @Param cursor query string false "Курсор пагинации (whs:zone:cell:cnt:itm:lot:serial)"
// @Param limit query int false "Размер страницы (по умолчанию 50, максимум 200)"
// @Success 200 {object} wrapper.Data{data=dto.ListBalancesResponse} "список остатков"
func (h *ServiceHandler) listBalances(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()

	req := &dto.ListBalancesRequest{
		Query:   q.Get("q"),
		RowType: q.Get("row_type"),
		Cursor:  q.Get("cursor"),
	}

	var err error
	if req.WarehouseID, err = parseOptionalIntQuery(r, "warehouse_id"); err != nil {
		return nil, err
	}
	if req.ZoneID, err = parseOptionalIntQuery(r, "zone_id"); err != nil {
		return nil, err
	}
	if req.CellID, err = parseOptionalIntQuery(r, "cell_id"); err != nil {
		return nil, err
	}
	if req.ContainerID, err = parseOptionalIntQuery(r, "container_id"); err != nil {
		return nil, err
	}
	if req.ItemID, err = parseOptionalIntQuery(r, "item_id"); err != nil {
		return nil, err
	}
	if limitPtr, err := parseOptionalIntQuery(r, "limit"); err != nil {
		return nil, err
	} else if limitPtr != nil {
		req.Limit = *limitPtr
	}

	res, err := h.service.ListBalances(r.Context(), req)
	if err != nil {
		return nil, err
	}

	return res, nil
}
