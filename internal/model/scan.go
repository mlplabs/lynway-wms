package model

type ScanEntityType string

// StockItemEntry товар на остатках (в ячейке или контейнере)
type StockItemEntry struct {
	ItemID           int     `json:"item_id"`
	Name             string  `json:"name"`
	ManufacturerName *string `json:"manufacturer_name,omitempty"`
	SKU              *string `json:"sku,omitempty"`
	Barcode          *string `json:"barcode,omitempty"`
	LotID            *int    `json:"lot_id,omitempty"`
	LotName          *string `json:"lot_name,omitempty"`
	SerialID         *int    `json:"serial_id,omitempty"`
	SerialName       *string `json:"serial_name,omitempty"`
	Quantity         int     `json:"quantity"`
}

// NestedContainerEntry вложенный контейнер (1 уровень)
type NestedContainerEntry struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	Type                 int    `json:"type"`
	Depth                int    `json:"depth"`
	ItemsCount           int    `json:"items_count"`            // кол-во товарных позиций внутри этого контейнера
	ChildContainersCount int    `json:"child_containers_count"` // кол-во вложенных контейнеров 1-го уровня
}

// ContainerLocationInfo текущее расположение контейнера
type ContainerLocationInfo struct {
	WhsID      int     `json:"whs_id"`
	WhsName    string  `json:"whs_name"`
	ZoneID     int     `json:"zone_id"`
	ZoneName   string  `json:"zone_name"`
	ZoneType   string  `json:"zone_type"`
	CellID     *int    `json:"cell_id,omitempty"`
	CellName   *string `json:"cell_name,omitempty"`
	ParentID   int     `json:"parent_id"`
	ParentName *string `json:"parent_name,omitempty"`
}

// ContainerDetails детальная карточка / рентген контейнера (1 уровень вложенности)
type ContainerDetails struct {
	ID         int                    `json:"id"`
	Name       string                 `json:"name"`
	Type       int                    `json:"type"`
	ParentID   int                    `json:"parent_id"`
	RootID     int                    `json:"root_id"`
	Depth      int                    `json:"depth"`
	Location   *ContainerLocationInfo `json:"location,omitempty"` // nil если тара ещё «в воздухе»
	Containers []NestedContainerEntry `json:"containers"`         // дочерние контейнеры (parent_id = id)
	Items      []StockItemEntry       `json:"items"`              // товары прямо в этом контейнере (container_id = id)
}

// CellDetails детальная карточка ячейки (1 уровень вложенности)
type CellDetails struct {
	ID            int                    `json:"id"`
	Name          string                 `json:"name"`
	WhsID         int                    `json:"whs_id"`
	WhsName       string                 `json:"whs_name"`
	ZoneID        int                    `json:"zone_id"`
	ZoneName      string                 `json:"zone_name"`
	ZoneType      string                 `json:"zone_type"`
	NotAllowedIn  bool                   `json:"not_allowed_in"`
	NotAllowedOut bool                   `json:"not_allowed_out"`
	IsService     bool                   `json:"is_service"`
	Containers    []NestedContainerEntry `json:"containers"` // корневые контейнеры в этой ячейке (parent_id = 0)
	Items         []StockItemEntry       `json:"items"`      // штучные товары в ячейке без тары (container_id IS NULL)
}

// ScanResult универсальный ответ на GET /v1/scan?code=...
type ScanResult struct {
	Type      ScanEntityType    `json:"type"`
	Item      *ItemDetails      `json:"item,omitempty"`
	Items     []ItemDetails     `json:"items,omitempty"` // если по SKU совпало несколько товаров
	Container *ContainerDetails `json:"container,omitempty"`
	Cell      *CellDetails      `json:"cell,omitempty"`
}
