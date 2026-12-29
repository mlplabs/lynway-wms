package dto

import "time"

// PrintJobItem задание печати в списке административного раздела.
type PrintJobItem struct {
	ID            int       `json:"id" example:"42"`
	PrinterID     *int      `json:"printer_id,omitempty" example:"3"`
	PrinterName   *string   `json:"printer_name,omitempty" example:"Zebra ZD421"`
	PrinterType   *string   `json:"printer_type,omitempty" example:"thermal"`
	PrintType     *int      `json:"print_type,omitempty" example:"1"`
	Status        int       `json:"status" example:"0"`
	ErrorText     *string   `json:"error_text,omitempty" example:"Printer is offline"`
	CreatedBy     *int      `json:"created_by,omitempty" example:"1"`
	CreatedByName *string   `json:"created_by_name,omitempty" example:"Администратор"`
	CreatedAt     time.Time `json:"created_at" example:"2026-12-24T15:30:00Z"`
}
