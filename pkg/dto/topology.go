package dto

type UpdateWarehouseRequest struct {
	Name string `json:"name"`
}

type WarehouseResponse struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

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

type CellResponse struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	WhsID         int    `json:"whs_id"`
	ZoneID        int    `json:"zone_id"`
	PassageID     int    `json:"passage_id"`
	RackID        int    `json:"rack_id"`
	SectionID     int    `json:"section_id"`
	Floor         int    `json:"floor"`
	Number        int    `json:"number"`
	NotAllowedIn  bool   `json:"not_allowed_in"`
	NotAllowedOut bool   `json:"not_allowed_out"`
}

type CellsResponse []CellResponse
