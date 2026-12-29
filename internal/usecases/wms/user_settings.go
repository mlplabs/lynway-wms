package wms

import (
	"context"
	"fmt"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) listPrinters(ctx context.Context) ([]model.Printer, error) {
	if s.print == nil {
		return []model.Printer{}, nil
	}
	printers, err := s.print.ListPrinters(ctx)
	if err != nil {
		return nil, fmt.Errorf("list printers: %w", err)
	}
	return printers, nil
}

func printerTypeMatches(actual, expected string) bool {
	return actual == "" || actual == expected
}

func validatePrinterSelection(printers []model.Printer, id *int, expectedType string) error {
	if id == nil {
		return nil
	}
	if *id <= 0 {
		return pkgErr.NewBadRequest(fmt.Errorf("invalid printer id"))
	}
	for _, p := range printers {
		if p.Id != *id {
			continue
		}
		if !printerTypeMatches(p.Type, expectedType) {
			return pkgErr.NewBadRequest(fmt.Errorf("printer %d has type %q, expected %q", *id, p.Type, expectedType))
		}
		return nil
	}
	return pkgErr.NewBadRequest(fmt.Errorf("printer %d not found", *id))
}

// defaultPrinterID выбирает принтер по умолчанию: сначала принтер нужного типа
// и в сети, затем просто принтер нужного типа или без типа. При равенстве — с меньшим ID.
func defaultPrinterID(printers []model.Printer, printerType string) *int {
	bestScore := -1
	bestID := 0
	for _, p := range printers {
		if !printerTypeMatches(p.Type, printerType) {
			continue
		}
		score := 0
		if p.Type == printerType {
			score += 2
		}
		if p.IsOnline {
			score++
		}
		if score > bestScore {
			bestScore = score
			bestID = p.Id
		}
	}
	if bestScore < 0 {
		return nil
	}
	id := bestID
	return &id
}

func effectivePrinterID(printers []model.Printer, selected *int, printerType string) *int {
	if selected != nil {
		for _, p := range printers {
			if p.Id == *selected && printerTypeMatches(p.Type, printerType) {
				id := p.Id
				return &id
			}
		}
	}
	return defaultPrinterID(printers, printerType)
}

func effectiveUserSettings(stored *dbo.UserSettings, printers []model.Printer) model.UserSettings {
	var thermal, document *int
	if stored != nil {
		thermal = stored.ThermalPrinterID
		document = stored.DocumentPrinterID
	}
	return model.UserSettings{
		ThermalPrinterID:  effectivePrinterID(printers, thermal, model.PrinterTypeThermal),
		DocumentPrinterID: effectivePrinterID(printers, document, model.PrinterTypeDocument),
	}
}

func (s *Service) getEffectiveSettings(ctx context.Context, userID int) (model.UserSettings, error) {
	printers, err := s.listPrinters(ctx)
	if err != nil {
		return model.UserSettings{}, err
	}

	var stored *dbo.UserSettings
	if userID > 0 {
		stored, err = s.whs.GetUserSettings(ctx, userID)
		if err != nil {
			return model.UserSettings{}, err
		}
	}
	return effectiveUserSettings(stored, printers), nil
}

func (s *Service) GetMySettings(ctx context.Context, userID int) (model.UserSettings, error) {
	return s.getEffectiveSettings(ctx, userID)
}

func (s *Service) UpdateMySettings(ctx context.Context, userID int, req *dto.UpdateUserSettingsRequest) (model.UserSettings, error) {
	printers, err := s.listPrinters(ctx)
	if err != nil {
		return model.UserSettings{}, err
	}

	if err := validatePrinterSelection(printers, req.ThermalPrinterID, model.PrinterTypeThermal); err != nil {
		return model.UserSettings{}, err
	}
	if err := validatePrinterSelection(printers, req.DocumentPrinterID, model.PrinterTypeDocument); err != nil {
		return model.UserSettings{}, err
	}

	// В режиме без авторизации (Zero Config) пользовательских настроек нет:
	// всегда используются принтеры по умолчанию.
	if userID <= 0 {
		return effectiveUserSettings(nil, printers), nil
	}

	if err := s.whs.UpsertUserSettings(ctx, userID, req.ThermalPrinterID, req.DocumentPrinterID); err != nil {
		return model.UserSettings{}, err
	}

	return effectiveUserSettings(&dbo.UserSettings{
		ThermalPrinterID:  req.ThermalPrinterID,
		DocumentPrinterID: req.DocumentPrinterID,
	}, printers), nil
}
