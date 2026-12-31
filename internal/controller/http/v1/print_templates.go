package v1

import (
	"errors"
	"fmt"
	"net/http"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	"github.com/mlplabs/lynway-wms/internal/usecases/printtemplate"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// listPrintTemplates
// @Tags Printing
// @Summary список шаблонов печати
// @Router /api/v1/print-templates [get]
// @Success 200 {object} wrapper.Data{data=[]dto.PrintTemplate} "каталог шаблонов"
func (h *ServiceHandler) listPrintTemplates(w http.ResponseWriter, r *http.Request) (any, error) {
	if h.templates == nil {
		return nil, errors.New("template service is not configured")
	}
	list, err := h.templates.List(r.Context())
	if err != nil {
		return nil, mapPrintTemplateError(err)
	}
	res := make([]dto.PrintTemplate, 0, len(list))
	for i := range list {
		res = append(res, printTemplateToDTO(&list[i]))
	}
	return res, nil
}

// getPrintTemplate
// @Tags Printing
// @Summary шаблон печати по идентификатору
// @Router /api/v1/print-templates/{id} [get]
// @Param id path int true "идентификатор шаблона"
// @Success 200 {object} wrapper.Data{data=dto.PrintTemplate} "шаблон печати"
func (h *ServiceHandler) getPrintTemplate(w http.ResponseWriter, r *http.Request) (any, error) {
	if h.templates == nil {
		return nil, errors.New("template service is not configured")
	}
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}
	tpl, err := h.templates.Get(r.Context(), id)
	if err != nil {
		return nil, mapPrintTemplateError(err)
	}
	res := printTemplateToDTO(tpl)
	return &res, nil
}

// createPrintTemplate
// @Tags Printing
// @Summary создание шаблона печати
// @Router /api/v1/print-templates [post]
// @Param request body dto.CreatePrintTemplateRequest true "данные шаблона"
// @Success 200 {object} wrapper.Data{data=dto.PrintTemplate} "созданный шаблон"
func (h *ServiceHandler) createPrintTemplate(w http.ResponseWriter, r *http.Request) (any, error) {
	if h.templates == nil {
		return nil, errors.New("template service is not configured")
	}
	req, err := getCreatePrintTemplateRequest(r)
	if err != nil {
		return nil, err
	}
	tpl, err := h.templates.Create(r.Context(), printtemplate.Input{
		Name:      req.Name,
		PrintType: printcfg.PrintType(req.PrintType),
		Body:      req.Body,
	}, model.UserIdPtrFromContext(r.Context()))
	if err != nil {
		return nil, mapPrintTemplateError(err)
	}
	res := printTemplateToDTO(tpl)
	return &res, nil
}

// updatePrintTemplate
// @Tags Printing
// @Summary перезапись текущего шаблона печати
// @Router /api/v1/print-templates/{id} [patch]
// @Param id path int true "идентификатор шаблона"
// @Param request body dto.UpdatePrintTemplateRequest true "данные шаблона"
// @Success 200 {object} wrapper.Data{data=dto.PrintTemplate} "обновлённый шаблон"
func (h *ServiceHandler) updatePrintTemplate(w http.ResponseWriter, r *http.Request) (any, error) {
	if h.templates == nil {
		return nil, errors.New("template service is not configured")
	}
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}
	req, err := getUpdatePrintTemplateRequest(r)
	if err != nil {
		return nil, err
	}
	tpl, err := h.templates.Update(r.Context(), id, printtemplate.Input{
		Name:      req.Name,
		PrintType: printcfg.PrintType(req.PrintType),
		Body:      req.Body,
	}, model.UserIdPtrFromContext(r.Context()))
	if err != nil {
		return nil, mapPrintTemplateError(err)
	}
	res := printTemplateToDTO(tpl)
	return &res, nil
}

// deletePrintTemplate
// @Tags Printing
// @Summary удаление шаблона печати
// @Router /api/v1/print-templates/{id} [delete]
// @Param id path int true "идентификатор шаблона"
// @Success 200
func (h *ServiceHandler) deletePrintTemplate(w http.ResponseWriter, r *http.Request) error {
	if h.templates == nil {
		return errors.New("template service is not configured")
	}
	id, err := getIdParam(r)
	if err != nil {
		return err
	}
	if err := h.templates.Delete(r.Context(), id); err != nil {
		return mapPrintTemplateError(err)
	}
	return nil
}

// previewPrintTemplate
// @Tags Printing
// @Summary проверка и SVG-предпросмотр JSON-шаблона
// @Router /api/v1/print-templates/preview [post]
// @Param request body dto.PreviewPrintTemplateRequest true "JSON-шаблон"
// @Success 200 {object} wrapper.Data{data=dto.PrintTemplatePreviewResponse} "результат предпросмотра"
func (h *ServiceHandler) previewPrintTemplate(w http.ResponseWriter, r *http.Request) (any, error) {
	if h.templates == nil {
		return nil, errors.New("template service is not configured")
	}
	req, err := getPreviewPrintTemplateRequest(r)
	if err != nil {
		return nil, err
	}
	preview, err := h.templates.Preview(printcfg.PrintType(req.PrintType), req.Body)
	if err != nil {
		return nil, mapPrintTemplateError(err)
	}
	return &dto.PrintTemplatePreviewResponse{
		MediaKind: string(preview.Media.Kind),
		WidthMM:   preview.Media.WidthMM,
		HeightMM:  preview.Media.HeightMM,
		SVG:       preview.SVG,
	}, nil
}

// getCreatePrintTemplateRequest читает тело запроса на создание шаблона.
func getCreatePrintTemplateRequest(r *http.Request) (*dto.CreatePrintTemplateRequest, error) {
	req := dto.CreatePrintTemplateRequest{}
	if err := decodeJSONBody(r, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

// getUpdatePrintTemplateRequest читает тело запроса на перезапись шаблона.
func getUpdatePrintTemplateRequest(r *http.Request) (*dto.UpdatePrintTemplateRequest, error) {
	req := dto.UpdatePrintTemplateRequest{}
	if err := decodeJSONBody(r, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

// getPreviewPrintTemplateRequest читает тело запроса на проверку и предпросмотр шаблона.
func getPreviewPrintTemplateRequest(r *http.Request) (*dto.PreviewPrintTemplateRequest, error) {
	req := dto.PreviewPrintTemplateRequest{}
	if err := decodeJSONBody(r, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

// printTemplateToDTO преобразует шаблон каталога в DTO.
func printTemplateToDTO(tpl *printtemplate.Template) dto.PrintTemplate {
	return dto.PrintTemplate{
		ID:        tpl.ID,
		Name:      tpl.Name,
		PrintType: string(tpl.PrintType),
		Body:      tpl.Body,
		MediaKind: string(tpl.Media.Kind),
		WidthMM:   tpl.Media.WidthMM,
		HeightMM:  tpl.Media.HeightMM,
		CreatedBy: tpl.CreatedBy,
		UpdatedBy: tpl.UpdatedBy,
		CreatedAt: tpl.CreatedAt,
		UpdatedAt: tpl.UpdatedAt,
	}
}

// mapPrintTemplateError преобразует ошибки каталога шаблонов в HTTP-ошибки.
func mapPrintTemplateError(err error) error {
	switch {
	case errors.Is(err, printtemplate.ErrNotFound):
		return pkgErr.NewNotFound("PRINT_TEMPLATE_NOT_FOUND", err)
	case errors.Is(err, printtemplate.ErrInvalidName),
		errors.Is(err, printtemplate.ErrInvalidPrintType),
		errors.Is(err, printtemplate.ErrValidation):
		return pkgErr.NewBadRequest(err)
	default:
		return fmt.Errorf("print templates: %w", err)
	}
}
