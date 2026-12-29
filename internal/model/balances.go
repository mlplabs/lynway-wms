package model

type BalanceFilter struct {
	Query       string
	WarehouseID *int
	ZoneID      *int
	CellID      *int
	ContainerID *int
	ItemID      *int
	RowType     string // "" | "item" | "empty_container"
	Cursor      string
	Limit       int
}

type BalanceRow struct {
	ID            string
	RowType       string // "item" | "empty_container"
	WarehouseID   int
	WarehouseName string
	ZoneID        int
	ZoneName      string
	CellID        *int
	CellName      *string
	ContainerID   *int
	ContainerName *string
	ContainerPath *string
	ItemID        *int
	ItemName      *string
	ItemSKU       *string
	ItemBarcode   *string
	LotID         *int
	LotName       *string
	SerialID      *int
	SerialName    *string
	Quantity      int
}
