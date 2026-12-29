package model

import "time"

type HistoryFilter struct {
	Query       string
	Direction   string // "" | "in" (quantity > 0) | "out" (quantity < 0)
	RowID       string // точечный отбор всех проводок одной операции / строки документа
	WarehouseID *int
	ZoneID      *int
	CellID      *int
	ContainerID *int
	ItemID      *int
	UserID      *int
	Cursor      string // "{unix_nano}:{ctid}"
	Limit       int
}

type HistoryRow struct {
	ID            string // синтетический ID для UI ("{unix_nano}:{ctid}")
	RowID         string // UUID операции / будущая связь со строкой документа
	CreatedAt     time.Time
	WarehouseID   int
	WarehouseName string
	ZoneID        int
	ZoneName      string
	CellID        *int
	CellName      *string
	ContainerID   *int
	ContainerName *string
	ItemID        *int
	ItemName      *string
	ItemSKU       *string
	LotID         *int
	LotName       *string
	SerialID      *int
	SerialName    *string
	Quantity      int // > 0 приход в локацию, < 0 расход из локации
	UserID        *int
	UserName      *string
}
