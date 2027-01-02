package v1

import (
	"errors"
	"fmt"
	"net/http"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// getBasePrintSettings
// @Tags Printing
// @Summary общие настройки печати из базового слоя
// @Router /api/v1/settings/base/print [get]
// @Success 200 {object} wrapper.Data{data=dto.PrintSettings} "настройки печати"
func (h *ServiceHandler) getBasePrintSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	settings, err := h.service.GetBasePrintSettings(r.Context())
	if err != nil {
		return nil, mapPrintSettingsError(err)
	}
	return printSettingsToDTO(settings), nil
}

// updateBasePrintSettings
// @Tags Printing
// @Summary точечное изменение общих настроек печати
// @Router /api/v1/settings/base/print [patch]
// @Param request body dto.PrintSettingsPatch true "изменения настроек печати"
// @Success 200 {object} wrapper.Data{data=dto.PrintSettings} "обновлённые настройки печати"
func (h *ServiceHandler) updateBasePrintSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := getPrintSettingsPatchRequest(r)
	if err != nil {
		return nil, err
	}
	settings, err := h.service.UpdateBasePrintSettings(r.Context(), printSettingsPatchFromDTO(req))
	if err != nil {
		return nil, mapPrintSettingsError(err)
	}
	return printSettingsToDTO(settings), nil
}

// getUserPrintSettings
// @Tags Printing
// @Summary настройки печати пользователя
// @Router /api/v1/settings/users/{id}/print [get]
// @Param id path int true "идентификатор пользователя"
// @Success 200 {object} wrapper.Data{data=dto.PrintSettings} "настройки печати пользователя"
func (h *ServiceHandler) getUserPrintSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	userID, err := getPositiveIdParam(r)
	if err != nil {
		return nil, err
	}
	settings, err := h.service.GetUserPrintSettings(r.Context(), userID)
	if err != nil {
		return nil, mapPrintSettingsError(err)
	}
	return printSettingsToDTO(settings), nil
}

// updateUserPrintSettings
// @Tags Printing
// @Summary точечное изменение настроек печати пользователя
// @Router /api/v1/settings/users/{id}/print [patch]
// @Param id path int true "идентификатор пользователя"
// @Param request body dto.PrintSettingsPatch true "изменения настроек печати"
// @Success 200 {object} wrapper.Data{data=dto.PrintSettings} "обновлённые настройки печати пользователя"
func (h *ServiceHandler) updateUserPrintSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	userID, err := getPositiveIdParam(r)
	if err != nil {
		return nil, err
	}
	req, err := getPrintSettingsPatchRequest(r)
	if err != nil {
		return nil, err
	}
	settings, err := h.service.UpdateUserPrintSettings(r.Context(), userID, printSettingsPatchFromDTO(req))
	if err != nil {
		return nil, mapPrintSettingsError(err)
	}
	return printSettingsToDTO(settings), nil
}

// getPositiveIdParam читает положительный целочисленный параметр id из пути.
func getPositiveIdParam(r *http.Request) (int, error) {
	id, err := getIdParam(r)
	if err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("id must be positive"))
	}
	return id, nil
}

// getPrintSettingsPatchRequest декодирует тело запроса на изменение настроек печати.
func getPrintSettingsPatchRequest(r *http.Request) (*dto.PrintSettingsPatch, error) {
	req := dto.PrintSettingsPatch{}
	if err := decodeJSONBody(r, &req); err != nil {
		return nil, err
	}
	return &req, nil
}

// printSettingsPatchFromDTO преобразует DTO-запрос в доменный патч printcfg.
func printSettingsPatchFromDTO(req *dto.PrintSettingsPatch) printcfg.SettingsPatch {
	res := printcfg.SettingsPatch{}
	if req == nil {
		return res
	}
	if req.Printers != nil {
		printers := make(map[printcfg.PrinterKind]printcfg.PrinterPatch, 2)
		if req.Printers.Thermal != nil {
			printers[printcfg.Thermal] = printPrinterPatchFromDTO(req.Printers.Thermal)
		}
		if req.Printers.Document != nil {
			printers[printcfg.Document] = printPrinterPatchFromDTO(req.Printers.Document)
		}
		res.Printers = printers
	}
	if len(req.PrintTypes) > 0 {
		types := make(map[printcfg.PrintType]printcfg.PrintTypePatch, len(req.PrintTypes))
		for printType, item := range req.PrintTypes {
			patch := printcfg.PrintTypePatch{}
			if item.Printer != nil {
				printer := printPrinterPatchFromDTO(item.Printer)
				patch.Printer = &printer
			}
			if item.Template != nil {
				template := printcfg.TemplatePatch{
					State:      printcfg.SettingState(item.Template.State),
					TemplateID: item.Template.TemplateID,
				}
				patch.Template = &template
			}
			types[printcfg.PrintType(printType)] = patch
		}
		res.PrintTypes = types
	}
	return res
}

// printPrinterPatchFromDTO преобразует DTO-операцию принтера в доменную.
func printPrinterPatchFromDTO(in *dto.PrintPrinterPatch) printcfg.PrinterPatch {
	return printcfg.PrinterPatch{
		State:     printcfg.SettingState(in.State),
		PrinterID: in.PrinterID,
	}
}

// printSettingsToDTO преобразует доменное представление настроек печати в DTO.
func printSettingsToDTO(in *printcfg.PrintSettings) *dto.PrintSettings {
	if in == nil {
		return nil
	}
	res := &dto.PrintSettings{
		Scope:      in.Scope,
		UserID:     in.UserID,
		Printers:   printKindSettingsToDTO(in.Printers),
		PrintTypes: make([]dto.PrintTypeSettings, 0, len(in.PrintTypes)),
	}
	for _, item := range in.PrintTypes {
		res.PrintTypes = append(res.PrintTypes, dto.PrintTypeSettings{
			PrintType: string(item.PrintType),
			Printer:   printTypePrinterToDTO(item.Printer),
			Template:  printTemplateSettingToDTO(item.Template),
			Status:    string(item.Status),
			Reason:    item.Reason,
		})
	}
	return res
}

// printKindSettingsToDTO преобразует настройки принтеров по видам устройств.
func printKindSettingsToDTO(in map[printcfg.PrinterKind]printcfg.PrinterKindSettings) dto.PrintKindSettings {
	return dto.PrintKindSettings{
		Thermal:  printKindPrinterToDTO(in[printcfg.Thermal]),
		Document: printKindPrinterToDTO(in[printcfg.Document]),
	}
}

// printKindPrinterToDTO преобразует настройку принтера вида устройства.
func printKindPrinterToDTO(in printcfg.PrinterKindSettings) dto.PrintPrinterSetting {
	return dto.PrintPrinterSetting{
		Own:       printerOwnToDTO(in.Own),
		Effective: printerEffectiveToDTO(in.Effective),
		Status:    string(in.Status),
		Reason:    in.Reason,
	}
}

// printTypePrinterToDTO преобразует настройку принтера типа печати.
func printTypePrinterToDTO(in printcfg.PrintTypePrinterSettings) dto.PrintPrinterSetting {
	return dto.PrintPrinterSetting{
		Own:       printerOwnToDTO(in.Own),
		Effective: printerEffectiveToDTO(in.Effective),
		Status:    string(in.Status),
		Reason:    in.Reason,
	}
}

// printerOwnToDTO преобразует собственное значение принтера.
func printerOwnToDTO(in printcfg.PrinterOwn) dto.PrintPrinterOwn {
	return dto.PrintPrinterOwn{State: string(in.State), PrinterID: in.PrinterID}
}

// printerEffectiveToDTO преобразует эффективное значение принтера.
func printerEffectiveToDTO(in printcfg.EffectivePrinter) dto.PrintPrinterEffective {
	return dto.PrintPrinterEffective{
		State:     string(in.State),
		PrinterID: in.PrinterID,
		Name:      in.Name,
		Source:    string(in.Source),
	}
}

// printTemplateSettingToDTO преобразует настройку шаблона типа печати.
func printTemplateSettingToDTO(in printcfg.PrintTypeTemplateSettings) dto.PrintTemplateSetting {
	return dto.PrintTemplateSetting{
		Own: dto.PrintTemplateOwn{
			State:      string(in.Own.State),
			TemplateID: in.Own.TemplateID,
		},
		Effective: dto.PrintTemplateEffective{
			State:      string(in.Effective.State),
			TemplateID: in.Effective.TemplateID,
			Source:     string(in.Effective.Source),
		},
		Status: string(in.Status),
		Reason: in.Reason,
	}
}

// mapPrintSettingsError преобразует ошибки настроек печати в HTTP-ошибки.
func mapPrintSettingsError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return pkgErr.NewNotFound("USER_NOT_FOUND", err)
	case errors.Is(err, printcfg.ErrInvalidSetting),
		errors.Is(err, printcfg.ErrUserScopeUnavailable),
		errors.Is(err, printcfg.ErrInvalidPrinterKind),
		errors.Is(err, printcfg.ErrInvalidPrintType),
		errors.Is(err, printcfg.ErrPrinterNotFound),
		errors.Is(err, printcfg.ErrPrinterIncompatible),
		errors.Is(err, printcfg.ErrTemplateNotFound),
		errors.Is(err, printcfg.ErrTemplateIncompatible):
		return pkgErr.NewBadRequest(err)
	default:
		return fmt.Errorf("print settings: %w", err)
	}
}
