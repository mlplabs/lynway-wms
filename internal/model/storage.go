package model

import (
	"time"

	"github.com/google/uuid"
)

// Location координаты на складе
type Location struct {
	WhsID       int
	ZoneID      int
	CellID      *int
	ContainerID *int
	LotID       *int
	SerialID    *int
}

// StorageRow строка регистра хранения
type StorageRow struct {
	RowID       uuid.UUID
	RowTime     time.Time
	WhsID       int
	ZoneID      int
	CellID      *int
	ContainerID *int
	ItemID      *int
	LotID       *int
	SerialID    *int
	Quantity    int
	CreatedBy   *int
}

// ZoneMeta метаданные зоны
type ZoneMeta struct {
	ID       int
	WhsID    int
	Type     string
	IsSystem bool
	HasCells bool
}

// CellMeta метаданные ячейки
type CellMeta struct {
	ID            int
	WhsID         int
	ZoneID        int
	NotAllowedIn  bool
	NotAllowedOut bool
}

// ContainerMeta метаданные контейнера
type ContainerMeta struct {
	ID       int
	ParentID int
	RootID   int
	Depth    int
}

// ContainerStockItem элемент хранения остатков
type ContainerStockItem struct {
	ContainerID int
	ItemID      *int
	LotID       *int
	SerialID    *int
	Quantity    int
}

type InboxRecord struct {
	Key          string
	ResponseCode int
	ResponseBody []byte
}
