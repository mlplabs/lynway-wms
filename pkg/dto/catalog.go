package dto

import (
	"encoding/json"
	"time"
)

type ResolveAction string

const (
	ActionFound   ResolveAction = "FOUND"
	ActionCloned  ResolveAction = "CLONED"
	ActionCreated ResolveAction = "CREATED"
	ActionUpdated ResolveAction = "UPDATED"
)

type SearchHit struct {
	ID   int             `json:"id"`
	Type string          `json:"type"`
	Name string          `json:"name"`
	Attr json.RawMessage `json:"attr" swaggertype:"object"`
}

//func SearchHitsToDTO(items []model.SearchHit) []SearchHit {
//	res := make([]SearchHit, 0, len(items))
//	for _, it := range items {
//		attr := it.Attr
//		if len(attr) == 0 {
//			attr = json.RawMessage(`{}`)
//		}
//		res = append(res, SearchHit{
//			ID:   it.ID,
//			Type: it.Type,
//			Name: it.Name,
//			Attr: attr,
//		})
//	}
//	return res
//}

type ItemsListResponse struct {
	Items      []ItemResponse `json:"items"`
	NextCursor string         `json:"next_cursor"`
	HasMore    bool           `json:"has_more"`
}

type ManufacturersListResponse struct {
	Items      []ManufacturerResponse `json:"items"`
	NextCursor string                 `json:"next_cursor"`
	HasMore    bool                   `json:"has_more"`
}

type ListItemsParams struct {
	Limit          int
	Cursor         string
	Query          string
	Tag            string
	ManufacturerID int
	InStockOnly    bool
}

type ListManufacturersParams struct {
	Limit  int
	Cursor string
	Query  string
}

type ItemResponse struct {
	ID               int             `json:"id"`
	Name             string          `json:"name"`
	ManufacturerID   *int            `json:"manufacturer_id,omitempty"`
	ManufacturerName *string         `json:"manufacturer_name,omitempty"`
	SKU              *string         `json:"sku,omitempty"`
	Barcode          *string         `json:"barcode,omitempty"`
	Description      *string         `json:"description,omitempty"`
	Tags             []string        `json:"tags"`
	Attributes       json.RawMessage `json:"attributes"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type ItemSuggest struct {
	ID               int             `json:"id"`
	Name             string          `json:"name"`
	ManufacturerID   *int            `json:"manufacturer_id,omitempty"`
	ManufacturerName *string         `json:"manufacturer_name,omitempty"`
	SKU              *string         `json:"sku,omitempty"`
	Barcode          *string         `json:"barcode,omitempty"`
	Tags             []string        `json:"tags"`
	Attributes       json.RawMessage `json:"attributes"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

type ItemsSuggestResponse []ItemSuggest

type ManufacturerResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ManufacturerSuggest struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ManufacturersSuggestResponse []ManufacturerSuggest

type UpdateItemRequest struct {
	Name           string          `json:"name"`
	ManufacturerID *int            `json:"manufacturer_id"`
	SKU            *string         `json:"sku"`
	Barcode        *string         `json:"barcode"`
	Description    *string         `json:"description"`
	Tags           []string        `json:"tags"`
	Attributes     json.RawMessage `json:"attributes"`
}

type UpdateManufacturerRequest struct {
	Name string `json:"name"`
}

type ResolveItemRequest struct {
	BaseID         *int            `json:"base_id"`
	Name           string          `json:"name"`
	ManufacturerID *int            `json:"manufacturer_id"`
	SKU            *string         `json:"sku"`
	Barcode        *string         `json:"barcode"`
	Tags           []string        `json:"tags"`
	Description    *string         `json:"description"`
	Attributes     json.RawMessage `json:"attributes"`
}

type ResolveItemResponse struct {
	Item   *ItemResponse `json:"item"`
	Action ResolveAction `json:"action"`
}

// ResolveManufacturerRequest - FCC структура запроса создания/выбора производителя
type ResolveManufacturerRequest struct {
	BaseID *int   `json:"base_id"`
	Name   string `json:"name"`
}

// ResolveManufacturerResponse - структура ответа создания/выбора производителя
type ResolveManufacturerResponse struct {
	Manufacturer *ManufacturerResponse `json:"manufacturer"`
	Action       ResolveAction         `json:"action"`
}
