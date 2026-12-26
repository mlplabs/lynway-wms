package dto

type UpdateWarehouseRequest struct {
	Name string `json:"name"`
}

// WarehouseResponse элемент ответа списка складов
type WarehouseResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// WarehousesResponse ответ списка складов
type WarehousesResponse []WarehouseResponse

type ZoneResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	IsSystem    bool   `json:"is_system"`
	WarehouseID int    `json:"warehouse_id"`
	HasCells    bool   `json:"has_cells"`
	AllowCarry  bool   `json:"allow_carry"`
}

type ZonesResponse []ZoneResponse

// В dto.CellResponse (pkg/dto/cell_batch.go):
type CellResponse struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	WhsID         int     `json:"whs_id"`
	ZoneID        int     `json:"zone_id"`
	PassageID     int     `json:"passage_id"`
	RackID        int     `json:"rack_id"`
	SectionID     int     `json:"section_id"`
	Floor         int     `json:"floor"`
	Number        int     `json:"number"`
	SzLength      int     `json:"sz_length"`
	SzWidth       int     `json:"sz_width"`
	SzHeight      int     `json:"sz_height"`
	SzVolume      float64 `json:"sz_volume"`
	SzWeight      float64 `json:"sz_weight"`
	IsSizeFree    bool    `json:"is_size_free"`
	IsWeightFree  bool    `json:"is_weight_free"`
	IsService     bool    `json:"is_service"`
	NotAllowedIn  bool    `json:"not_allowed_in"`
	NotAllowedOut bool    `json:"not_allowed_out"`
}

type CellsResponse []CellResponse

type CellContainerItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type CellStockItem struct {
	ItemID   int    `json:"item_id"`
	Name     string `json:"name"`
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}
