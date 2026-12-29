package dto

type ScanEntityType string

const (
	ScanEntityItem      ScanEntityType = "ITEM"
	ScanEntityCell      ScanEntityType = "CELL"
	ScanEntityContainer ScanEntityType = "CONTAINER"
)

type ItemStockLocation struct {
	WhsID         int     `json:"whs_id"`
	WhsName       string  `json:"whs_name"`
	ZoneID        int     `json:"zone_id"`
	ZoneName      string  `json:"zone_name"`
	ZoneType      string  `json:"zone_type"`
	CellID        *int    `json:"cell_id,omitempty"`
	CellName      *string `json:"cell_name,omitempty"`
	ContainerID   *int    `json:"container_id,omitempty"`
	ContainerName *string `json:"container_name,omitempty"`
	LotID         *int    `json:"lot_id,omitempty"`
	LotName       *string `json:"lot_name,omitempty"`
	SerialID      *int    `json:"serial_id,omitempty"`
	SerialName    *string `json:"serial_name,omitempty"`
	Quantity      int     `json:"quantity"`
}

type ItemDetailsResponse struct {
	ItemResponse
	TotalAvailable int                 `json:"total_available"`
	Locations      []ItemStockLocation `json:"locations"`
	Images         []ItemImageDTO      `json:"images"`
	Tags           []string            `json:"tags"`
}

type ItemImageDTO struct {
	ID        int    `json:"id"`
	URL       string `json:"url"`
	SortOrder int    `json:"sort_order"`
}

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

type NestedContainerEntry struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	Type                 int    `json:"type"`
	Depth                int    `json:"depth"`
	ItemsCount           int    `json:"items_count"`
	ChildContainersCount int    `json:"child_containers_count"`
}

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

type ContainerDetailsResponse struct {
	ID         int                    `json:"id"`
	Name       string                 `json:"name"`
	Type       int                    `json:"type"`
	ParentID   int                    `json:"parent_id"`
	RootID     int                    `json:"root_id"`
	Depth      int                    `json:"depth"`
	Location   *ContainerLocationInfo `json:"location,omitempty"`
	Containers []NestedContainerEntry `json:"containers"`
	Items      []StockItemEntry       `json:"items"`
}

type CellDetailsResponse struct {
	ID            int                    `json:"id"`
	Name          string                 `json:"name"`
	WhsID         int                    `json:"whs_id"`
	WhsName       string                 `json:"whs_name"`
	ZoneID        int                    `json:"zone_id"`
	ZoneName      string                 `json:"zone_name"`
	ZoneType      string                 `json:"zone_type"`
	PassageID     int                    `json:"passage_id"`
	RackID        int                    `json:"rack_id"`
	SectionID     int                    `json:"section_id"`
	Floor         int                    `json:"floor"`
	Number        int                    `json:"number"`
	SzLength      int                    `json:"sz_length"`
	SzWidth       int                    `json:"sz_width"`
	SzHeight      int                    `json:"sz_height"`
	SzVolume      float64                `json:"sz_volume"`
	SzWeight      float64                `json:"sz_weight"`
	IsSizeFree    bool                   `json:"is_size_free"`
	IsWeightFree  bool                   `json:"is_weight_free"`
	NotAllowedIn  bool                   `json:"not_allowed_in"`
	NotAllowedOut bool                   `json:"not_allowed_out"`
	IsService     bool                   `json:"is_service"`
	Containers    []NestedContainerEntry `json:"containers"`
	Items         []StockItemEntry       `json:"items"`
}

type ScanResponse struct {
	Type      ScanEntityType            `json:"type"`
	Item      *ItemDetailsResponse      `json:"item,omitempty"`
	Items     []ItemDetailsResponse     `json:"items,omitempty"`
	Container *ContainerDetailsResponse `json:"container,omitempty"`
	Cell      *CellDetailsResponse      `json:"cell,omitempty"`
}
