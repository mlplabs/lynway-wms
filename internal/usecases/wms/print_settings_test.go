package wms

import (
	"context"
	"errors"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/config"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

type settingsUserRepo struct {
	repository.PgRepository
	existing map[int]bool
}

func (r settingsUserRepo) GetUserByID(_ context.Context, id int) (*dbo.User, error) {
	if r.existing[id] {
		return &dbo.User{ID: id}, nil
	}
	return nil, repository.ErrNotFound
}

func newSettingsServiceWithConfig(
	cfg *config.Config,
	whs repository.PgRepository,
) *Service {
	store := workconfig.NewMemoryStore()
	settings := workconfig.NewService(store)
	common := workconfig.NewCommon(store)
	repo := settingsPrintRepo{
		printers: []model.Printer{
			{Id: 1, Type: model.PrinterTypeThermal, IsOnline: true},
		},
	}
	return &Service{
		cfg:               cfg,
		whs:               whs,
		printSetupService: NewPrintSetupService(settings, common, nil, repo),
	}
}

func TestUserPrintSettingsUnavailableWhenAuthDisabled(t *testing.T) {
	ctx := context.Background()
	service := newSettingsServiceWithConfig(
		&config.Config{Auth: config.Auth{Mode: config.AuthModeNone}},
		nil,
	)

	if _, err := service.GetUserPrintSettings(ctx, 1); !errors.Is(err, printcfg.ErrUserScopeUnavailable) {
		t.Fatalf("get user settings: expected ErrUserScopeUnavailable, got %v", err)
	}
	if _, err := service.UpdateUserPrintSettings(ctx, 1, printcfg.SettingsPatch{}); !errors.Is(err, printcfg.ErrUserScopeUnavailable) {
		t.Fatalf("update user settings: expected ErrUserScopeUnavailable, got %v", err)
	}

	// Общие настройки остаются доступны без авторизации.
	if _, err := service.GetBasePrintSettings(ctx); err != nil {
		t.Fatalf("get base settings: %v", err)
	}
}

func TestUserPrintSettingsCheckUserExists(t *testing.T) {
	ctx := context.Background()
	service := newSettingsServiceWithConfig(
		&config.Config{Auth: config.Auth{Mode: config.AuthModeLocal}},
		settingsUserRepo{existing: map[int]bool{7: true}},
	)

	settings, err := service.GetUserPrintSettings(ctx, 7)
	if err != nil {
		t.Fatalf("get existing user settings: %v", err)
	}
	if settings.Scope != "user" || settings.UserID != 7 {
		t.Fatalf("scope = %q user = %d", settings.Scope, settings.UserID)
	}
	if _, err := service.UpdateUserPrintSettings(ctx, 7, printcfg.SettingsPatch{}); err != nil {
		t.Fatalf("update existing user settings: %v", err)
	}

	if _, err := service.GetUserPrintSettings(ctx, 99); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("get missing user: expected ErrNotFound, got %v", err)
	}
	if _, err := service.UpdateUserPrintSettings(ctx, 99, printcfg.SettingsPatch{}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("update missing user: expected ErrNotFound, got %v", err)
	}
}
