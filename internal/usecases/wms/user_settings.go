package wms

import (
	"context"
	"errors"
	"fmt"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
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

func (s *Service) getEffectiveSettings(ctx context.Context, userID int) (model.UserSettings, error) {
	return s.GetMySettings(ctx, userID)
}

func (s *Service) GetMySettings(ctx context.Context, userID int) (model.UserSettings, error) {
	if s.printSetupService == nil {
		return model.UserSettings{}, errors.New("print configuration is not configured")
	}
	settings, err := s.printSetupService.GetUserSettings(ctx, userID)
	if err != nil {
		return model.UserSettings{}, err
	}
	return model.UserSettings{
		ThermalPrinterID:  settings.ThermalPrinterID,
		DocumentPrinterID: settings.DocumentPrinterID,
	}, nil
}

func (s *Service) UpdateMySettings(
	ctx context.Context,
	userID int,
	req *dto.UpdateUserSettingsRequest,
) (model.UserSettings, error) {
	if s.printSetupService == nil {
		return model.UserSettings{}, errors.New("print configuration is not configured")
	}
	if req == nil {
		return model.UserSettings{}, pkgErr.NewBadRequest(errors.New("request is required"))
	}
	settings, err := s.printSetupService.UpdateUserSettings(
		ctx, userID, req.ThermalPrinterID, req.DocumentPrinterID,
	)
	if err != nil {
		if errors.Is(err, printcfg.ErrPrinterNotFound) || errors.Is(err, printcfg.ErrPrinterIncompatible) {
			return model.UserSettings{}, pkgErr.NewBadRequest(err)
		}
		return model.UserSettings{}, err
	}
	return model.UserSettings{
		ThermalPrinterID:  settings.ThermalPrinterID,
		DocumentPrinterID: settings.DocumentPrinterID,
	}, nil
}
