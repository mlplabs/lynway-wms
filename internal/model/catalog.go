package model

import (
	"encoding/json"
	"time"
)

type ResolveAction string

type SearchHit struct {
	ID   int
	Type string
	Name string
	Attr json.RawMessage
}

type ListItemsFilter struct {
	Limit          int
	CursorID       int
	Query          string
	Tag            string
	ManufacturerID int
	InStockOnly    bool
}

type ListManufacturersFilter struct {
	Limit    int
	CursorID int
	Query    string
}

// Item - номенклатура
type Item struct {
	ID               int
	Name             string
	ManufacturerID   *int
	ManufacturerName *string
	SKU              *string
	Barcode          *string
	Description      *string
	Tags             []string
	Attributes       json.RawMessage
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Manufacturer - производитель
type Manufacturer struct {
	ID   int
	Name string
}

// ResolveManufacturerRequest - FCC структура запроса создания/выбора производителя
type ResolveManufacturerRequest struct {
	BaseID *int
	Name   string
}

// ResolveManufacturerResponse - структура ответа создания/выбора производителя
type ResolveManufacturerResponse struct {
	Manufacturer *Manufacturer
	Action       ResolveAction
}

type ResolveItemRequest struct {
	BaseID         *int
	Name           string
	ManufacturerID *int
	SKU            *string
	Barcode        *string
	Tags           []string
	Description    *string
	Attributes     json.RawMessage
}

type ResolveItemResponse struct {
	Item   *Item
	Action ResolveAction
}

type UpdateItemRequest struct {
	Name           string
	ManufacturerID *int
	SKU            *string
	Barcode        *string
	Description    *string
	Tags           []string
	Attributes     json.RawMessage
}

type UpdateManufacturerRequest struct {
	Name string
}

type ItemStockLocation struct {
	WhsID         int
	WhsName       string
	ZoneID        int
	ZoneName      string
	ZoneType      string
	CellID        *int
	CellName      *string
	ContainerID   *int
	ContainerName *string
	LotID         *int
	LotName       *string
	SerialID      *int
	SerialName    *string
	Quantity      int
}

type ItemDetails struct {
	Item
	TotalAvailable int
	Locations      []ItemStockLocation
	Images         []ItemImageDTO
}

type ItemImageDTO struct {
	ID        int
	URL       string
	SortOrder int
}

type ItemImage struct {
	ID        int
	ItemID    int
	FilePath  string
	MimeType  string
	SortOrder int
	CreatedAt time.Time
}
