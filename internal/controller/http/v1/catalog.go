package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// listItems
// @Tags Catalog
// @Summary список номенклатуры (бесконечный скролл)
// @Router /api/v1/items [get]
// @Param limit query int false "количество записей (по умолчанию 50, макс 200)"
// @Param cursor query string false "курсор пагинации"
// @Param q query string false "поиск по названию, артикулу или штрихкоду"
// @Param tag query string false "фильтр по тегу"
// @Param manufacturer_id query int false "фильтр по производителю"
// @Param in_stock_only query bool false "только товары с остатком в зонах хранения"
// @Success 200 {object} wrapper.Data{data=dto.ItemsListResponse} "список номенклатуры"
func (h *ServiceHandler) listItems(w http.ResponseWriter, r *http.Request) (any, error) {
	limit, cursorID, err := getPaginationParams(r)
	if err != nil {
		return nil, err
	}

	var manufacturerID int
	if mStr := r.URL.Query().Get("manufacturer_id"); mStr != "" {
		mID, err := strconv.Atoi(mStr)
		if err != nil || mID < 0 {
			return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid manufacturer_id parameter"))
		}
		manufacturerID = mID
	}

	inStockOnly, _ := strconv.ParseBool(r.URL.Query().Get("in_stock_only"))

	filter := model.ListItemsFilter{
		Limit:          limit,
		CursorID:       cursorID,
		Query:          r.URL.Query().Get("q"),
		Tag:            r.URL.Query().Get("tag"),
		ManufacturerID: manufacturerID,
		InStockOnly:    inStockOnly,
	}

	items, hasMore, err := h.service.ListItems(r.Context(), filter)
	if err != nil {
		return nil, err
	}

	res := &dto.ItemsListResponse{
		Items:   make([]dto.ItemResponse, 0, len(items)),
		HasMore: hasMore,
	}
	for i := range items {
		res.Items = append(res.Items, *itemToDTO(&items[i]))
	}
	if hasMore && len(items) > 0 {
		res.NextCursor = encodeIDCursor(items[len(items)-1].ID)
	}

	return res, nil
}

// listManufacturers
// @Tags Catalog
// @Summary список производителей (бесконечный скролл)
// @Router /api/v1/manufacturers [get]
// @Param limit query int false "количество записей (по умолчанию 50, макс 200)"
// @Param cursor query string false "курсор пагинации"
// @Param q query string false "поиск по названию"
// @Success 200 {object} wrapper.Data{data=dto.ManufacturersListResponse} "список производителей"
func (h *ServiceHandler) listManufacturers(w http.ResponseWriter, r *http.Request) (any, error) {
	limit, cursorID, err := getPaginationParams(r)
	if err != nil {
		return nil, err
	}

	filter := model.ListManufacturersFilter{
		Limit:    limit,
		CursorID: cursorID,
		Query:    r.URL.Query().Get("q"),
	}

	list, hasMore, err := h.service.ListManufacturers(r.Context(), filter)
	if err != nil {
		return nil, err
	}

	res := &dto.ManufacturersListResponse{
		Items:   make([]dto.ManufacturerResponse, 0, len(list)),
		HasMore: hasMore,
	}
	for i := range list {
		res.Items = append(res.Items, *manufacturerToDTO(&list[i]))
	}
	if hasMore && len(list) > 0 {
		res.NextCursor = encodeIDCursor(list[len(list)-1].ID)
	}

	return res, nil
}

// searchItems godoc
// @Summary      Поиск номенклатуры
// @Description  Глобальный поиск номенклатуры по названию, артикулу и описанию
// @Tags         Catalog
// @Produce      json
// @Param        q query string true "поисковая строка"
// @Param        l query int false "количество результатов, по-умолчанию 10"
// @Success      200 {object} wrapper.Data{data=[]dto.SearchHit} "результаты поиска"
// @Router       /api/v1/items/search [get]
func (h *ServiceHandler) searchItems(w http.ResponseWriter, r *http.Request) (any, error) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		return nil, pkgErr.NewBadRequest(errors.New("query parameter q is required"))
	}

	limit := 10
	if rawL := r.URL.Query().Get("l"); rawL != "" {
		parsed, err := strconv.Atoi(rawL)
		if err != nil || parsed <= 0 {
			return nil, pkgErr.NewBadRequest(errors.New("invalid query parameter l"))
		}
		limit = parsed
	}

	hits, err := h.service.SearchItems(r.Context(), q, limit)
	if err != nil {
		return nil, err
	}

	return searchHitsToDTO(hits), nil
}

// searchItemsByBarcode godoc
// @Summary      Поиск номенклатуры по штрихкоду
// @Description  Глобальный поиск номенклатуры по штрихкоду и точному артикулу
// @Tags         Catalog
// @Produce      json
// @Param        q query string true "поисковая строка"
// @Param        l query int false "количество результатов, по-умолчанию 10"
// @Success      200 {object} wrapper.Data{data=[]dto.SearchHit} "результаты поиска"
// @Router       /api/v1/items/barcodes/search [get]
func (h *ServiceHandler) searchItemsByBarcode(w http.ResponseWriter, r *http.Request) (any, error) {
	q, limit, err := parseSearchParams(r)
	if err != nil {
		return nil, err
	}
	hits, err := h.service.SearchItemsByBarcode(r.Context(), q, limit)
	if err != nil {
		return nil, err
	}
	return searchHitsToDTO(hits), nil
}

// searchItemsByTag godoc
// @Summary      Поиск тегов номенклатуры
// @Description  Глобальный поиск по тегам номенклатуры
// @Tags         Catalog
// @Produce      json
// @Param        q query string true "поисковая строка"
// @Param        l query int false "количество результатов, по-умолчанию 10"
// @Success      200 {object} wrapper.Data{data=[]dto.SearchHit} "результаты поиска"
// @Router       /api/v1/items/tags/search [get]
func (h *ServiceHandler) searchItemsByTag(w http.ResponseWriter, r *http.Request) (any, error) {
	q, limit, err := parseSearchParams(r)
	if err != nil {
		return nil, err
	}
	hits, err := h.service.SearchItemsByTag(r.Context(), q, limit)
	if err != nil {
		return nil, err
	}
	return searchHitsToDTO(hits), nil
}

// searchManufacturers godoc
// @Summary      Поиск производителей
// @Description  Глобальный поиск производителей по наименованию
// @Tags         Catalog
// @Produce      json
// @Param        q query string true "поисковая строка"
// @Param        l query int false "количество результатов, по-умолчанию 10"
// @Success      200 {object} wrapper.Data{data=[]dto.SearchHit} "результаты поиска"
// @Router       /api/v1/manufacturers/search [get]
func (h *ServiceHandler) searchManufacturers(w http.ResponseWriter, r *http.Request) (any, error) {
	q, limit, err := parseSearchParams(r)
	if err != nil {
		return nil, err
	}
	hits, err := h.service.SearchManufacturers(r.Context(), q, limit)
	if err != nil {
		return nil, err
	}
	return searchHitsToDTO(hits), nil
}

// itemsSuggest
// @Tags Catalog
// @Summary поиск номенклатуры для автокомплита
// @Description точное совпадение по `barcode`/`sku` или нечеткое по `name` и `tags` через `pg_trgm`)
// @Router /api/v1/items/suggest [get]
// @Param q query string true "поисковая строка"
// @Param l query int false "количество результатов, по-умолчанию 10"
// @Success	200 {object} wrapper.Data{data=dto.ItemsSuggestResponse} "список номенклатуры"
func (h *ServiceHandler) itemsSuggest(w http.ResponseWriter, r *http.Request) (any, error) {
	search := getQueryParam(r)

	limit, err := getLimitSuggestParam(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.ItemsSuggest(r.Context(), search, limit)
	if err != nil {
		return nil, err
	}

	return itemsSuggestToDTO(res), nil
}

// manufacturersSuggest
// @Tags Catalog
// @Summary поиск производителя для автокомплита
// @Description совпадение по `name`)
// @Router /api/v1/manufacturers/suggest [get]
// @Param q query string true "поисковая строка"
// @Param l query int false "количество результатов, по-умолчанию 10"
// @Success	200 {object} wrapper.Data{data=dto.ManufacturersSuggestResponse} "список производителей"
func (h *ServiceHandler) manufacturersSuggest(w http.ResponseWriter, r *http.Request) (any, error) {
	search := getQueryParam(r)

	limit, err := getLimitSuggestParam(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.ManufacturersSuggest(r.Context(), search, limit)
	if err != nil {
		return nil, err
	}

	return manufacturersSuggestToDTO(res), nil
}

// getItemById
// @Tags Catalog
// @Summary возвращает элемент номенклатуры
// @Router /api/v1/items/{id} [get]
// @Param id path int true "идентификатор номенклатуры"
// @Success	200 {object} wrapper.Data{data=dto.ItemResponse} "элемент номенклатуры"
func (h *ServiceHandler) getItemById(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	item, err := h.service.GetItemById(r.Context(), id)
	if err != nil {
		return nil, err
	}

	return itemToDTO(item), nil
}

// getManufacturerById
// @Tags Catalog
// @Summary возвращает элемент производителя
// @Router /api/v1/manufacturers/{id} [get]
// @Param id path int true "идентификатор производителя"
// @Success	200 {object} wrapper.Data{data=dto.ManufacturerResponse} "элемент производителя"
func (h *ServiceHandler) getManufacturerById(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	item, err := h.service.GetManufacturerById(r.Context(), id)
	if err != nil {
		return nil, err
	}

	return manufacturerToDTO(item), nil
}

// updateItem
// @Tags Catalog
// @Summary обновляет элемент номенклатуры
// @Router /api/v1/items/{id} [patch]
// @Param id path int true "идентификатор номенклатуры"
// @Param request body dto.UpdateItemRequest true "данные номенклатуры"
// @Success	200 {object} wrapper.Data{data=dto.ItemResponse} "элемент номенклатуры"
func (h *ServiceHandler) updateItem(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	req, err := getUpdateItemRequest(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.UpdateItem(r.Context(), id, req)
	if err != nil {
		return nil, err
	}

	return itemToDTO(res), nil
}

// updateManufacturer
// @Tags Catalog
// @Summary обновляет элемент производителя
// @Router /api/v1/manufacturers/{id} [patch]
// @Param id path int true "идентификатор производителя"
// @Param request body dto.UpdateManufacturerRequest true "данные производителя"
// @Success	200 {object} wrapper.Data{data=dto.ManufacturerResponse} "элемент производителя"
func (h *ServiceHandler) updateManufacturer(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	req, err := getUpdateManufacturerRequest(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.UpdateManufacturer(r.Context(), id, req)
	if err != nil {
		return nil, err
	}

	return manufacturerToDTO(res), nil
}

// itemsResolve
// @Tags Catalog
// @Summary обновляет или создает новый элемент номенклатуры
// @Description **«FCC»**:
// @Description   - Передан `base_id` + ключевые поля (`name`, `sku`, `barcode`) **изменены** -> создает новый `Item`, наследуя `image_path`, `tags`, `attributes` из оригинала.
// @Description   - Передан `base_id` + ключевые поля **не изменены** -> возвращает оригинал.
// @Router /api/v1/items/resolve [post]
// @Param request body dto.ResolveItemRequest true "данные производителя"
// @Success	200 {object} wrapper.Data{data=dto.ResolveItemResponse} "элемент производителя"
func (h *ServiceHandler) itemsResolve(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := getResolveItemRequest(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.ResolveItem(r.Context(), req)
	if err != nil {
		return nil, err
	}

	return &dto.ResolveItemResponse{
		Item:   itemToDTO(res.Item),
		Action: dto.ResolveAction(res.Action),
	}, nil
}

// manufacturersResolve
// @Tags Catalog
// @Summary обновляет или создает новый элемент производителя
// @Description **«FCC»**:
// @Description   - Передан `base_id` + ключевые поля (`name`) **изменены** -> создает новый `Manufacturer`.
// @Description   - Передан `base_id` + ключевые поля **не изменены** -> возвращает оригинал.
// @Router /api/v1/manufacturers/resolve [post]
// @Param request body dto.ResolveManufacturerRequest true "данные производителя"
// @Success	200 {object} wrapper.Data{data=dto.ResolveManufacturerResponse} "элемент производителя"
func (h *ServiceHandler) manufacturersResolve(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := getResolveManufacturerRequest(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.ResolveManufacturer(r.Context(), req)
	if err != nil {
		return nil, err
	}

	return &dto.ResolveManufacturerResponse{
		Manufacturer: manufacturerToDTO(res.Manufacturer),
		Action:       dto.ResolveAction(res.Action),
	}, nil
}

// tagsSuggest
// @Tags Catalog
// @Summary поиск тегов для автокомплита
// @Description возвращает уникальные теги из существующей номенклатуры
// @Router /api/v1/items/tags/suggest [get]
// @Param q query string false "поисковая строка"
// @Param l query int false "количество результатов, по-умолчанию 20"
// @Success 200 {object} wrapper.Data{data=[]string} "список тегов"
func (h *ServiceHandler) tagsSuggest(w http.ResponseWriter, r *http.Request) (any, error) {
	search := getQueryParam(r)

	limit, err := getLimitSuggestParam(r)
	if err != nil {
		return nil, err
	}

	res, err := h.service.SearchTags(r.Context(), search, limit)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func itemToDTO(in *model.Item) *dto.ItemResponse {
	if in == nil {
		return nil
	}

	return &dto.ItemResponse{
		ID:               in.ID,
		Name:             in.Name,
		ManufacturerID:   in.ManufacturerID,
		ManufacturerName: in.ManufacturerName,
		SKU:              in.SKU,
		Barcode:          in.Barcode,
		Description:      in.Description,
		Tags:             in.Tags,
		Attributes:       in.Attributes,
		CreatedAt:        in.CreatedAt,
		UpdatedAt:        in.UpdatedAt,
	}
}

func itemsSuggestToDTO(in []model.Item) *dto.ItemsSuggestResponse {
	res := dto.ItemsSuggestResponse{}
	for _, item := range in {
		res = append(res, dto.ItemSuggest{
			ID:               item.ID,
			Name:             item.Name,
			ManufacturerID:   item.ManufacturerID,
			ManufacturerName: item.ManufacturerName,
			SKU:              item.SKU,
			Barcode:          item.Barcode,
			Tags:             item.Tags,
			Attributes:       item.Attributes,
			CreatedAt:        item.CreatedAt,
			UpdatedAt:        item.UpdatedAt,
		})
	}

	return &res
}

func manufacturerToDTO(in *model.Manufacturer) *dto.ManufacturerResponse {
	if in == nil {
		return nil
	}
	return &dto.ManufacturerResponse{
		ID:   in.ID,
		Name: in.Name,
	}
}

func manufacturersSuggestToDTO(in []model.Manufacturer) *dto.ManufacturersSuggestResponse {
	res := dto.ManufacturersSuggestResponse{}
	for _, item := range in {
		res = append(res, dto.ManufacturerSuggest{
			ID:   item.ID,
			Name: item.Name,
		})
	}

	return &res
}

func getUpdateItemRequest(r *http.Request) (*model.UpdateItemRequest, error) {
	req := dto.UpdateItemRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.UpdateItemRequest{
		Name:           req.Name,
		ManufacturerID: req.ManufacturerID,
		SKU:            req.SKU,
		Barcode:        req.Barcode,
		Description:    req.Description,
		Tags:           req.Tags,
		Attributes:     req.Attributes,
	}, nil
}

func getUpdateManufacturerRequest(r *http.Request) (*model.UpdateManufacturerRequest, error) {
	req := dto.UpdateManufacturerRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.UpdateManufacturerRequest{
		Name: req.Name,
	}, nil
}

func getResolveItemRequest(r *http.Request) (*model.ResolveItemRequest, error) {
	req := dto.ResolveItemRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.ResolveItemRequest{
		BaseID:         req.BaseID,
		Name:           req.Name,
		ManufacturerID: req.ManufacturerID,
		SKU:            req.SKU,
		Barcode:        req.Barcode,
		Tags:           req.Tags,
		Attributes:     req.Attributes,
	}, nil
}

func getResolveManufacturerRequest(r *http.Request) (*model.ResolveManufacturerRequest, error) {
	req := dto.ResolveManufacturerRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.ResolveManufacturerRequest{
		BaseID: req.BaseID,
		Name:   req.Name,
	}, nil
}
