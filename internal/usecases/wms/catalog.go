package wms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

var (
	ErrEmptyName            = errors.New("name cannot be empty")
	ErrBarcodeAlreadyExists = errors.New("barcode already assigned to another item")
)

const (
	AutocompleteMaxLimit     int = 50
	AutocompleteDefaultLimit int = 20
)

func (s *Service) SearchItems(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []model.SearchHit{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	return s.whs.SearchItems(ctx, q, limit)
}
func (s *Service) SearchItemsByBarcode(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []model.SearchHit{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	return s.whs.SearchItemsByBarcode(ctx, q, limit)
}

func (s *Service) SearchItemsByTag(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []model.SearchHit{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	return s.whs.SearchItemsByTag(ctx, q, limit)
}

func (s *Service) ListItems(ctx context.Context, filter model.ListItemsFilter) ([]model.Item, bool, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	filter.Tag = strings.TrimSpace(filter.Tag)
	return s.whs.ListItems(ctx, filter)
}

func (s *Service) SearchManufacturers(ctx context.Context, query string, limit int) ([]model.SearchHit, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return []model.SearchHit{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	return s.whs.SearchManufacturers(ctx, q, limit)
}

func (s *Service) ListManufacturers(ctx context.Context, filter model.ListManufacturersFilter) ([]model.Manufacturer, bool, error) {
	filter.Query = strings.TrimSpace(filter.Query)
	return s.whs.ListManufacturers(ctx, filter)
}

// ManufacturersSuggest — автокомплит производителей через pg_trgm
func (s *Service) ManufacturersSuggest(ctx context.Context, query string, limit int) ([]model.Manufacturer, error) {
	q := strings.TrimSpace(query)

	if limit <= 0 || limit > AutocompleteMaxLimit {
		limit = AutocompleteDefaultLimit
	}
	return s.whs.ManufacturersSuggest(ctx, q, limit)
}

func (s *Service) GetManufacturerById(ctx context.Context, id int) (*model.Manufacturer, error) {
	return s.whs.GetManufacturerById(ctx, id)
}

// ResolveManufacturer — Find, Clone or Create для производителей (точное совпадение по имени без учета регистра)
func (s *Service) ResolveManufacturer(ctx context.Context, in *model.ResolveManufacturerRequest) (*model.ResolveManufacturerResponse, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrEmptyName
	}

	if in.BaseID != nil && *in.BaseID > 0 {
		orig, err := s.whs.GetManufacturerById(ctx, *in.BaseID)
		if err != nil {
			return nil, err
		}

		if strings.EqualFold(strings.TrimSpace(orig.Name), name) {
			return &model.ResolveManufacturerResponse{Manufacturer: orig, Action: model.ActionFound}, nil
		}
	}

	existing, err := s.whs.FindManufacturerByName(ctx, name)
	if err == nil {
		action := model.ActionFound
		if in.BaseID != nil && *in.BaseID > 0 && existing.ID != *in.BaseID {
			action = model.ActionCloned
		}
		return &model.ResolveManufacturerResponse{Manufacturer: existing, Action: action}, nil
	}

	if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	created, err := s.whs.CreateManufacturer(ctx, &dbo.CreateManufacturerParams{
		Name:      name,
		CreatedBy: model.UserIdPtrFromContext(ctx),
	})

	action := model.ActionCreated
	if in.BaseID != nil && *in.BaseID > 0 {
		action = model.ActionCloned
	}
	return &model.ResolveManufacturerResponse{Manufacturer: created, Action: action}, nil
}

// UpdateManufacturer — прямое редактирование карточки производителя (исправление опечаток без клонирования)
func (s *Service) UpdateManufacturer(ctx context.Context, id int, in *model.UpdateManufacturerRequest) (*model.Manufacturer, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrEmptyName
	}

	err := s.whs.UpdateManufacturer(ctx, &dbo.UpdateManufacturerParams{
		ID:        id,
		Name:      name,
		UpdatedBy: model.UserIdPtrFromContext(ctx),
	})

	if err != nil {
		return nil, err
	}

	updated, err := s.whs.GetManufacturerById(ctx, id)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

// ItemsSuggest — поиск номенклатуры по barcode, sku, name (pg_trgm), tags, партии или серии
func (s *Service) ItemsSuggest(ctx context.Context, query string, limit int) ([]model.Item, error) {
	q := strings.TrimSpace(query)

	if limit <= 0 || limit > AutocompleteMaxLimit {
		limit = AutocompleteDefaultLimit
	}

	res, err := s.whs.ItemsSuggest(ctx, q, limit)
	if err != nil {
		return nil, err
	}

	return res, nil
}

// SearchTags — автокомплит существующих тегов
func (s *Service) SearchTags(ctx context.Context, query string, limit int) ([]string, error) {
	q := strings.TrimSpace(query)

	if limit <= 0 || limit > AutocompleteMaxLimit {
		limit = AutocompleteDefaultLimit
	}

	return s.whs.SearchTags(ctx, q, limit)
}

func (s *Service) GetItemById(ctx context.Context, id int) (*model.Item, error) {
	return s.whs.GetItemById(ctx, id)
}

// ResolveItem — ядро килер-фичи «Find, Clone or Create»
// Если передан base_id и дозаполняются только пустые поля (без конфликта с заполненными) — обновляет базовый товар.
func (s *Service) ResolveItem(ctx context.Context, in *model.ResolveItemRequest) (*model.ResolveItemResponse, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrEmptyName
	}

	sku := normalizeNullStr(in.SKU)
	barcode := normalizeNullStr(in.Barcode)
	desc := normalizeNullStr(in.Description)

	// 1. Если выбран базовый товар из списка
	var orig *model.Item

	if in.BaseID != nil && *in.BaseID > 0 {
		loaded, err := s.whs.GetItemById(ctx, *in.BaseID)
		if err != nil {
			return nil, err
		}

		orig = loaded
		descEnrich := orig.Description == nil && desc != nil

		// 1a. Ключевые поля полностью совпадают и дозаполнять нечего -> FOUND
		if isSameKeyFields(orig, name, in.ManufacturerID, sku, barcode) && !descEnrich {
			return &model.ResolveItemResponse{Item: orig, Action: model.ActionFound}, nil
		}

		// 1b. Изменились только ранее пустые (NULL) поля -> дозаполняем базовый товар (UPDATED)
		if canEnrichBaseItem(orig, name, in.ManufacturerID, sku, barcode, desc) {
			finalTags := orig.Tags
			if in.Tags != nil {
				finalTags = mergeTags(nil, in.Tags)
			}

			finalDesc := orig.Description
			if finalDesc == nil && desc != nil {
				finalDesc = desc
			}

			finalAttrs, err := mergeAttributes(orig, in.Attributes)
			if err != nil {
				return nil, err
			}

			err = s.whs.UpdateItem(ctx, dbo.UpdateItemParams{
				ID:             orig.ID,
				Name:           orig.Name,
				ManufacturerID: in.ManufacturerID,
				SKU:            sku,
				Barcode:        barcode,
				Description:    finalDesc,
				Tags:           finalTags,
				Attributes:     finalAttrs,
				UpdatedBy:      model.UserIdPtrFromContext(ctx),
			})
			if err != nil {
				return nil, err
			}

			updated, err := s.whs.GetItemById(ctx, orig.ID)
			if err != nil {
				return nil, err
			}

			return &model.ResolveItemResponse{Item: updated, Action: model.ActionUpdated}, nil
		}
	}

	// 2. Если ввод с нуля — проверяем, нет ли уже полного дубля в базе
	if orig == nil {
		existing, err := s.whs.FindExactItem(ctx, name, in.ManufacturerID, sku, barcode)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}

		if err == nil {
			return &model.ResolveItemResponse{Item: existing, Action: model.ActionFound}, nil
		}
	}

	// 3. Готовим теги и атрибуты для создания/клонирования
	var finalTags []string
	if orig != nil && in.Tags == nil {
		finalTags = mergeTags(orig, nil)
	} else {
		finalTags = mergeTags(nil, in.Tags)
	}

	finalAttrs, err := mergeAttributes(orig, in.Attributes)
	if err != nil {
		return nil, err
	}

	finalDesc := desc
	if orig != nil && finalDesc == nil {
		finalDesc = orig.Description
	}

	// 4. Создание нового или клонирование
	var created *model.Item

	err = s.whs.WithinTx(ctx, func(txRepo repository.PgRepository) error {
		newID, err := txRepo.CreateItem(ctx, &dbo.CreateItemParams{
			Name:           name,
			ManufacturerID: in.ManufacturerID,
			SKU:            sku,
			Barcode:        barcode,
			Tags:           finalTags,
			Description:    finalDesc,
			Attributes:     finalAttrs,
			CreatedBy:      model.UserIdPtrFromContext(ctx),
		})
		if err != nil {
			return err
		}

		created, err = txRepo.GetItemById(ctx, newID)
		return err
	})
	if err != nil {
		return nil, err
	}

	action := model.ActionCreated
	if orig != nil {
		action = model.ActionCloned
	}
	return &model.ResolveItemResponse{Item: created, Action: action}, nil
}

// GetItemWithStock — детальная карточка товара + агрегированные остатки из storage
func (s *Service) GetItemWithStock(ctx context.Context, id int) (*model.ItemDetails, error) {
	it, err := s.whs.GetItemById(ctx, id)
	if err != nil {
		return nil, err
	}

	locations, err := s.whs.GetItemStockLocation(ctx, id)
	if err != nil {
		return nil, err
	}

	var totalAvailable int

	for _, loc := range locations {
		if model.ZoneType(loc.ZoneType) != model.ZoneTypeDispatch {
			totalAvailable += loc.Quantity
		}
	}

	return &model.ItemDetails{
		Item:           *it,
		TotalAvailable: totalAvailable,
		Locations:      locations,
	}, nil
}

// UpdateItem — прямое редактирование карточки товара (исправление опечаток без клонирования)
func (s *Service) UpdateItem(ctx context.Context, id int, in *model.UpdateItemRequest) (*model.Item, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrEmptyName
	}

	attrs := in.Attributes
	if len(attrs) == 0 || string(attrs) == "null" {
		attrs = json.RawMessage(`{}`)
	}

	tags := mergeTags(nil, in.Tags)

	err := s.whs.UpdateItem(ctx, dbo.UpdateItemParams{
		ID:             id,
		Name:           name,
		ManufacturerID: in.ManufacturerID,
		SKU:            normalizeNullStr(in.SKU),
		Barcode:        normalizeNullStr(in.Barcode),
		Description:    normalizeNullStr(in.Description),
		Tags:           tags,
		Attributes:     attrs,
		UpdatedBy:      model.UserIdPtrFromContext(ctx),
	})

	if err != nil {
		return nil, err
	}

	updated, err := s.whs.GetItemById(ctx, id)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) DeleteManufacturer(ctx context.Context, id int) error {
	if id <= 0 {
		return repository.ErrNotFound
	}
	return s.whs.DeleteManufacturer(ctx, id)
}

func (s *Service) DeleteItem(ctx context.Context, id int) error {
	if id <= 0 {
		return repository.ErrNotFound
	}

	imageIDs, err := s.whs.DeleteItem(ctx, id)
	if err != nil {
		return err
	}

	for _, imageID := range imageIDs {
		s.DeleteItemImage(ctx, id, imageID)
	}

	return nil
}

// --- Helpers ---

func normalizeNullStr(s *string) *string {
	if s == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func equalStrPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(*a, *b)
}

func equalInt64Ptr(a, b *int) bool {
	if a == nil && b == nil {
		return true
	}

	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func isSameKeyFields(orig *model.Item, name string, mfgID *int, sku, barcode *string) bool {
	return strings.EqualFold(strings.TrimSpace(orig.Name), name) &&
		equalInt64Ptr(orig.ManufacturerID, mfgID) &&
		equalStrPtr(orig.SKU, sku) &&
		equalStrPtr(orig.Barcode, barcode)
}

// canEnrichBaseItem проверяет, что name не изменилось, уже заполненные поля не перезаписаны,
// а одно или несколько ранее пустых полей (manufacturer_id, sku, barcode, description) заполнены.
func canEnrichBaseItem(orig *model.Item, name string, mfgID *int, sku, barcode, desc *string) bool {
	if !strings.EqualFold(strings.TrimSpace(orig.Name), name) {
		return false
	}

	if orig.ManufacturerID != nil && !equalInt64Ptr(orig.ManufacturerID, mfgID) {
		return false
	}
	if orig.SKU != nil && !equalStrPtr(orig.SKU, sku) {
		return false
	}
	if orig.Barcode != nil && !equalStrPtr(orig.Barcode, barcode) {
		return false
	}

	enrichedMfg := orig.ManufacturerID == nil && mfgID != nil
	enrichedSKU := orig.SKU == nil && sku != nil
	enrichedBarcode := orig.Barcode == nil && barcode != nil
	enrichedDesc := orig.Description == nil && desc != nil

	return enrichedMfg || enrichedSKU || enrichedBarcode || enrichedDesc
}

func mergeTags(orig *model.Item, incoming []string) []string {
	seen := make(map[string]struct{})
	res := make([]string, 0)

	add := func(list []string) {
		for _, t := range list {
			clean := strings.TrimSpace(t)
			if clean == "" {
				continue
			}

			key := strings.ToLower(clean)
			if _, ok := seen[key]; !ok {
				seen[key] = struct{}{}

				res = append(res, clean)
			}
		}
	}

	if orig != nil {
		add(orig.Tags)
	}

	add(incoming)

	return res
}

func mergeAttributes(orig *model.Item, incoming json.RawMessage) ([]byte, error) {
	base := make(map[string]any)
	if orig != nil && len(orig.Attributes) > 0 {
		_ = json.Unmarshal(orig.Attributes, &base)
	}

	if len(incoming) > 0 && string(incoming) != "null" {
		var patch map[string]any
		if err := json.Unmarshal(incoming, &patch); err != nil {
			return nil, fmt.Errorf("invalid attributes json: %w", err)
		}

		for k, v := range patch {
			if v == nil {
				delete(base, k)
			} else {
				base[k] = v
			}
		}
	}
	return json.Marshal(base)
}
