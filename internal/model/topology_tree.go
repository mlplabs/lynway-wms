package model

type PassageSummary struct {
	PassageID    int
	CellsCount   int
	BlockedCount int
	ServiceCount int
}

type SectionSummary struct {
	SectionID    int
	CellsCount   int
	BlockedCount int
	Passages     []PassageSummary
}

type ZoneTreeSummary struct {
	ZoneID       int
	ZoneName     string
	ZoneType     string
	IsSystem     bool
	AllowCarry   bool
	CellsCount   int
	BlockedCount int
	Sections     []SectionSummary
}

type ListCellsFilter struct {
	WarehouseID int
	ZoneID      int
	SectionID   *int
	PassageID   *int
	Query       string
}
