package model

// AxisRange диапазон выбора
type AxisRange struct {
	From   int
	To     int
	Parity string // "all" | "even" | "odd"
}

// CellAxes диапазон выбора ячеек
type CellAxes struct {
	Section AxisRange
	Passage AxisRange
	Rack    AxisRange
	Floor   AxisRange
	Number  AxisRange
}

type CellCoord struct {
	Section int
	Passage int
	Rack    int
	Floor   int
	Number  int
	Name    string
}

type GenerateCellsParams struct {
	WhsID        int
	ZoneID       int
	Axes         CellAxes
	Mode         string // "create_only" | "upsert" | "update_only"
	SzLength     *float64
	SzWidth      *float64
	SzHeight     *float64
	SzVolume     *float64
	SzWeight     *float64
	IsSizeFree   *bool
	IsWeightFree *bool
}

type GenerateCellsResult struct {
	Created int
	Updated int
	Skipped int
}

type BatchPrintCellsResult struct {
	JobID      int
	CellsCount int
}
