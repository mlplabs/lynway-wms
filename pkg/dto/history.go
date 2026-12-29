package dto

import "time"

type ListHistoryRequest struct {
	Query       string `json:"q,omitempty"`
	Direction   string `json:"direction,omitempty"` // "" | "in" | "out"
	RowID       string `json:"row_id,omitempty"`    // фильтр по ID операции / строки документа
	WarehouseID *int   `json:"warehouse_id,omitempty"`
	ZoneID      *int   `json:"zone_id,omitempty"`
	CellID      *int   `json:"cell_id,omitempty"`
	ContainerID *int   `json:"container_id,omitempty"`
	ItemID      *int   `json:"item_id,omitempty"`
	UserID      *int   `json:"user_id,omitempty"`
	Cursor      string `json:"cursor,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type HistoryItem struct {
	ID            string    `json:"id" example:"1735054200000000000:(0,1)"`
	RowID         string    `json:"row_id" example:"550e8400-e29b-41d4-a716-446655440000"`
	CreatedAt     time.Time `json:"created_at" example:"2026-12-24T15:30:00Z"`
	WarehouseID   int       `json:"warehouse_id" example:"1"`
	WarehouseName string    `json:"warehouse_name" example:"Основной склад"`
	ZoneID        int       `json:"zone_id" example:"2"`
	ZoneName      string    `json:"zone_name" example:"Зона хранения"`
	CellID        *int      `json:"cell_id,omitempty" example:"15"`
	CellName      *string   `json:"cell_name,omitempty" example:"01-01-01-01-01"`
	ContainerID   *int      `json:"container_id,omitempty" example:"10"`
	ContainerName *string   `json:"container_name,omitempty" example:"Короб #10"`
	ItemID        *int      `json:"item_id,omitempty" example:"42"`
	ItemName      *string   `json:"item_name,omitempty" example:"Шуруповерт аккумуляторный"`
	ItemSKU       *string   `json:"item_sku,omitempty" example:"SKU-0042"`
	LotID         *int      `json:"lot_id,omitempty" example:"7"`
	LotName       *string   `json:"lot_name,omitempty" example:"LOT-2026-001"`
	SerialID      *int      `json:"serial_id,omitempty" example:"15"`
	SerialName    *string   `json:"serial_name,omitempty" example:"SN-000015"`
	Quantity      int       `json:"quantity" example:"-5"`
	UserID        *int      `json:"user_id,omitempty" example:"1"`
	UserName      *string   `json:"user_name,omitempty" example:"Иван Петров"`
}

type ListHistoryResponse struct {
	Items      []HistoryItem `json:"items"`
	NextCursor *string       `json:"next_cursor,omitempty"`
}
