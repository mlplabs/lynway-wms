package dto

type PassageSummary struct {
	PassageID    int `json:"passage_id"`
	CellsCount   int `json:"cells_count"`
	BlockedCount int `json:"blocked_count"`
	ServiceCount int `json:"service_count"`
}

type SectionSummary struct {
	SectionID    int              `json:"section_id"`
	CellsCount   int              `json:"cells_count"`
	BlockedCount int              `json:"blocked_count"`
	Passages     []PassageSummary `json:"passages"`
}

type ZoneTreeSummary struct {
	ZoneID       int              `json:"zone_id"`
	ZoneName     string           `json:"zone_name"`
	ZoneType     string           `json:"zone_type"`
	IsSystem     bool             `json:"is_system"`
	AllowCarry   bool             `json:"allow_carry"`
	CellsCount   int              `json:"cells_count"`
	BlockedCount int              `json:"blocked_count"`
	Sections     []SectionSummary `json:"sections"`
}

type WarehouseTreeResponse struct {
	WarehouseID int               `json:"warehouse_id"`
	Zones       []ZoneTreeSummary `json:"zones"`
}
