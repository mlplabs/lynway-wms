package wms

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
)

// GetBasePrintSettings возвращает общие настройки печати из базового слоя.
func (s *Service) GetBasePrintSettings(ctx context.Context) (*printcfg.PrintSettings, error) {
	if s.printSetupService == nil {
		return nil, errors.New("print configuration is not configured")
	}
	return s.printSetupService.GetBasePrintSettings(ctx)
}

// UpdateBasePrintSettings применяет точечные изменения к общим настройкам печати.
func (s *Service) UpdateBasePrintSettings(
	ctx context.Context,
	patch printcfg.SettingsPatch,
) (*printcfg.PrintSettings, error) {
	if s.printSetupService == nil {
		return nil, errors.New("print configuration is not configured")
	}
	return s.printSetupService.UpdateBasePrintSettings(ctx, patch)
}

// GetUserPrintSettings возвращает настройки печати указанного пользователя.
func (s *Service) GetUserPrintSettings(
	ctx context.Context,
	userID int,
) (*printcfg.PrintSettings, error) {
	if err := s.checkUserPrintSettingsScope(ctx, userID); err != nil {
		return nil, err
	}
	if s.printSetupService == nil {
		return nil, errors.New("print configuration is not configured")
	}
	return s.printSetupService.GetUserPrintSettings(ctx, userID)
}

// UpdateUserPrintSettings применяет точечные изменения к пользовательским настройкам печати.
func (s *Service) UpdateUserPrintSettings(
	ctx context.Context,
	userID int,
	patch printcfg.SettingsPatch,
) (*printcfg.PrintSettings, error) {
	if err := s.checkUserPrintSettingsScope(ctx, userID); err != nil {
		return nil, err
	}
	if s.printSetupService == nil {
		return nil, errors.New("print configuration is not configured")
	}
	return s.printSetupService.UpdateUserPrintSettings(ctx, userID, patch)
}

// checkUserPrintSettingsScope проверяет доступность пользовательского слоя,
// идентификатор и существование пользователя.
func (s *Service) checkUserPrintSettingsScope(ctx context.Context, userID int) error {
	if s.cfg != nil && s.cfg.IsAuthDisable() {
		return fmt.Errorf("%w: authorization is disabled", printcfg.ErrUserScopeUnavailable)
	}
	if userID <= 0 {
		return fmt.Errorf("%w: user id is required", printcfg.ErrInvalidSetting)
	}
	if s.whs == nil {
		return nil
	}
	if _, err := s.whs.GetUserByID(ctx, userID); err != nil {
		return err
	}
	return nil
}
