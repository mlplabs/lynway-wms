package v1

import (
	"net/http"
)

// listPrintJobs
// @Tags Printing
// @Summary список заданий печати
// @Router /api/v1/print-jobs [get]
// @Success 200 {object} wrapper.Data{data=[]dto.PrintJobItem} "очередь печати"
func (h *ServiceHandler) listPrintJobs(w http.ResponseWriter, r *http.Request) (any, error) {
	return h.service.ListPrintJobs(r.Context())
}
