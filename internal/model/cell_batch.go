package model

import "errors"

var (
	ErrInvalidAxesRange   = errors.New("invalid axes range")
	ErrBatchLimitExceeded = errors.New("batch cells limit exceeded")
	ErrCellNotEmpty       = errors.New("cannot delete cell with active stock or containers")
	ErrNoCellsInRange     = errors.New("no cells found in specified range")
)

type AxisRange struct {
	From   int
	To     int
	Parity string // "all" | "even" | "odd"
}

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
