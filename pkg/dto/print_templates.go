package dto

import (
	"encoding/json"
	"time"
)

// PrintTemplate текущий шаблон печати без истории версий.
type PrintTemplate struct {
	ID        int             `json:"id"`
	Name      string          `json:"name"`
	PrintType string          `json:"print_type"`
	Body      json.RawMessage `json:"body" swaggertype:"object"`
	MediaKind string          `json:"media_kind"`
	WidthMM   float64         `json:"width_mm"`
	HeightMM  float64         `json:"height_mm"`
	CreatedBy *int            `json:"created_by,omitempty"`
	UpdatedBy *int            `json:"updated_by,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// CreatePrintTemplateRequest создание шаблона печати.
type CreatePrintTemplateRequest struct {
	Name      string          `json:"name"`
	PrintType string          `json:"print_type"`
	Body      json.RawMessage `json:"body" swaggertype:"object"`
}

// UpdatePrintTemplateRequest перезапись текущего шаблона печати.
type UpdatePrintTemplateRequest struct {
	Name      string          `json:"name"`
	PrintType string          `json:"print_type"`
	Body      json.RawMessage `json:"body" swaggertype:"object"`
}

// PreviewPrintTemplateRequest серверная проверка и предпросмотр JSON-шаблона.
type PreviewPrintTemplateRequest struct {
	PrintType string          `json:"print_type"`
	Body      json.RawMessage `json:"body" swaggertype:"object"`
}

// PrintTemplatePreviewResponse результат проверки и SVG-предпросмотра шаблона.
type PrintTemplatePreviewResponse struct {
	MediaKind string  `json:"media_kind"`
	WidthMM   float64 `json:"width_mm"`
	HeightMM  float64 `json:"height_mm"`
	SVG       string  `json:"svg"`
}
