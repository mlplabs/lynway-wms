package dto

// AxisRange задаёт диапазон и чётность для одной оси координат.
type AxisRange struct {
	From   int    `json:"from" binding:"min=0"`
	To     int    `json:"to" binding:"min=0"`
	Parity string `json:"parity"` // "all" | "even" | "odd"
}

// CellAxes описывает 5 осей координат ячеек.
type CellAxes struct {
	Section AxisRange `json:"section"`
	Passage AxisRange `json:"passage"`
	Rack    AxisRange `json:"rack"`
	Floor   AxisRange `json:"floor"`
	Number  AxisRange `json:"number"`
}

// CellBatchAxesBase — базовый набор полей для всех пакетных операций по осям.
type CellBatchAxesBase struct {
	WhsID  int      `json:"whs_id" binding:"required,min=1"`
	ZoneID int      `json:"zone_id" binding:"required,min=1"`
	Axes   CellAxes `json:"axes" binding:"required"`
}

// GenerateCellsRequest — тело запроса POST /api/v1/cells/generate.
type GenerateCellsRequest struct {
	CellBatchAxesBase
	Mode         string   `json:"mode"` // "create_only" | "upsert" | "update_only"
	SzLength     *float64 `json:"sz_length,omitempty"`
	SzWidth      *float64 `json:"sz_width,omitempty"`
	SzHeight     *float64 `json:"sz_height,omitempty"`
	SzVolume     *float64 `json:"sz_volume,omitempty"`
	SzWeight     *float64 `json:"sz_weight,omitempty"`
	IsSizeFree   *bool    `json:"is_size_free,omitempty"`
	IsWeightFree *bool    `json:"is_weight_free,omitempty"`
}

// GenerateCellsResponse — ответ POST /api/v1/cells/generate.
type GenerateCellsResponse struct {
	Created int `json:"created"`
	Updated int `json:"updated"`
	Skipped int `json:"skipped"`
}

// BatchPrintCellsByAxesRequest — тело запроса POST /api/v1/cells/batch-print.
type BatchPrintCellsByAxesRequest struct {
	CellBatchAxesBase
	PrinterID int `json:"printer_id" binding:"required,min=1"`
}

// BatchPrintCellsResponse — ответ POST /api/v1/cells/batch-print.
type BatchPrintCellsResponse struct {
	JobID      int `json:"job_id"`
	CellsCount int `json:"cells_count"`
}

// BatchDeleteCellsByAxesRequest — тело запроса POST /api/v1/cells/batch-delete-axes.
type BatchDeleteCellsByAxesRequest struct {
	CellBatchAxesBase
}

// BatchDeleteCellsRequest — тело запроса POST /api/v1/cells/batch-delete (удаление выделенных в таблице).
type BatchDeleteCellsRequest struct {
	CellIDs []int `json:"cell_ids" binding:"required,min=1"`
}

// BatchDeleteCellsResponse — ответ для обоих вариантов удаления ячеек.
type BatchDeleteCellsResponse struct {
	Deleted int `json:"deleted"`
}

type UpdateCellRequest struct {
	Name          *string  `json:"name,omitempty"`
	NotAllowedIn  *bool    `json:"not_allowed_in,omitempty"`
	NotAllowedOut *bool    `json:"not_allowed_out,omitempty"`
	IsService     *bool    `json:"is_service,omitempty"`
	SzLength      *int     `json:"sz_length,omitempty"`
	SzWidth       *int     `json:"sz_width,omitempty"`
	SzHeight      *int     `json:"sz_height,omitempty"`
	SzVolume      *float64 `json:"sz_volume,omitempty"`
	SzWeight      *float64 `json:"sz_weight,omitempty"`
	IsSizeFree    *bool    `json:"is_size_free,omitempty"`
	IsWeightFree  *bool    `json:"is_weight_free,omitempty"`
}
