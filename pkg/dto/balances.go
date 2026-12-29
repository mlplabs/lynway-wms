package dto

type ListBalancesRequest struct {
	Query       string `json:"q,omitempty"`
	WarehouseID *int   `json:"warehouse_id,omitempty"`
	ZoneID      *int   `json:"zone_id,omitempty"`
	CellID      *int   `json:"cell_id,omitempty"`
	ContainerID *int   `json:"container_id,omitempty"`
	ItemID      *int   `json:"item_id,omitempty"`
	RowType     string `json:"row_type,omitempty"` // "" | "item" | "empty_container"
	Cursor      string `json:"cursor,omitempty"`
	Limit       int    `json:"limit,omitempty"`
}

type BalanceItem struct {
	ID            string  `json:"id" example:"1:2:15:0:42:0:0"`
	RowType       string  `json:"row_type" example:"item"`
	WarehouseID   int     `json:"warehouse_id" example:"1"`
	WarehouseName string  `json:"warehouse_name" example:"Основной склад"`
	ZoneID        int     `json:"zone_id" example:"2"`
	ZoneName      string  `json:"zone_name" example:"Зона хранения"`
	CellID        *int    `json:"cell_id,omitempty" example:"15"`
	CellName      *string `json:"cell_name,omitempty" example:"01-01-01-01-01"`
	ContainerID   *int    `json:"container_id,omitempty" example:"10"`
	ContainerName *string `json:"container_name,omitempty" example:"Короб #10"`
	ContainerPath *string `json:"container_path,omitempty" example:"Паллета #1 / Короб #10"`
	ItemID        *int    `json:"item_id,omitempty" example:"42"`
	ItemName      *string `json:"item_name,omitempty" example:"Шуруповерт аккумуляторный"`
	ItemSKU       *string `json:"item_sku,omitempty" example:"SKU-0042"`
	ItemBarcode   *string `json:"item_barcode,omitempty" example:"4601234567890"`
	LotID         *int    `json:"lot_id,omitempty" example:"7"`
	LotName       *string `json:"lot_name,omitempty" example:"LOT-2026-001"`
	SerialID      *int    `json:"serial_id,omitempty" example:"15"`
	SerialName    *string `json:"serial_name,omitempty" example:"SN-000015"`
	Quantity      int     `json:"quantity" example:"12"`
}

type ListBalancesResponse struct {
	Items      []BalanceItem `json:"items"`
	NextCursor *string       `json:"next_cursor,omitempty" example:"1:2:15:10:42:0:0"`
}
