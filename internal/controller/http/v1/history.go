package v1

import (
	"net/http"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// listHistory
// @Tags Storage
// @Summary журнал движений (проводки регистра storage)
// @Description Возвращает записи регистра движений storage «как есть» с поддержкой отборов по ячейке, товару, контейнеру, зоне, исполнителю и row_id (связь со строкой документа).
// @Router /api/v1/history [get]
// @Param q query string false "Поиск по товару, SKU, ячейке, таре, партии, серии или row_id"
// @Param direction query string false "Направление движения: in (приход, > 0) или out (расход, < 0)"
// @Param row_id query string false "Точный фильтр по UUID операции / строки документа"
// @Param warehouse_id query int false "Фильтр по ID склада"
// @Param zone_id query int false "Фильтр по ID зоны"
// @Param cell_id query int false "Фильтр по ID ячейки"
// @Param container_id query int false "Фильтр по ID контейнера"
// @Param item_id query int false "Фильтр по ID товара"
// @Param user_id query int false "Фильтр по ID исполнителя"
// @Param cursor query string false "Курсор пагинации"
// @Param limit query int false "Размер страницы (по умолчанию 50, максимум 200)"
// @Success 200 {object} wrapper.Data{data=dto.ListHistoryResponse} "журнал движений"
func (h *ServiceHandler) listHistory(w http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()

	req := &dto.ListHistoryRequest{
		Query:     q.Get("q"),
		Direction: q.Get("direction"),
		RowID:     q.Get("row_id"),
		Cursor:    q.Get("cursor"),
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
	if req.UserID, err = parseOptionalIntQuery(r, "user_id"); err != nil {
		return nil, err
	}
	if limitPtr, err := parseOptionalIntQuery(r, "limit"); err != nil {
		return nil, err
	} else if limitPtr != nil {
		req.Limit = *limitPtr
	}

	res, err := h.service.ListHistory(r.Context(), req)
	if err != nil {
		return nil, err
	}

	return res, nil
}
