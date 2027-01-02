package wms

import (
	"context"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

type settingsPrintRepo struct {
	PrintRepository
	printers []model.Printer
}

func (r settingsPrintRepo) ListPrinters(context.Context) ([]model.Printer, error) {
	return r.printers, nil
}

func newSettingsTestService() *Service {
	store := workconfig.NewMemoryStore()
	settings := workconfig.NewService(store)
	common := workconfig.NewCommon(store)
	repo := settingsPrintRepo{
		printers: []model.Printer{
			{Id: 1, Type: model.PrinterTypeDocument, IsOnline: false},
			{Id: 2, Type: model.PrinterTypeThermal, IsOnline: false},
			{Id: 3, Type: model.PrinterTypeDocument, IsOnline: true},
			{Id: 4, Type: model.PrinterTypeThermal, IsOnline: true},
		},
	}
	return &Service{printSetupService: NewPrintSetupService(settings, common, nil, repo)}
}

func TestUserSettingsDefaults(t *testing.T) {
	ctx := context.Background()
	service := newSettingsTestService()

	got, err := service.GetMySettings(ctx, 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 4 {
		t.Fatalf("expected default thermal printer 4, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 3 {
		t.Fatalf("expected default document printer 3, got %v", got.DocumentPrinterID)
	}
}

func TestUpdateUserSettingsPersistsThroughWorkconfig(t *testing.T) {
	ctx := context.Background()
	service := newSettingsTestService()

	thermalID := 2
	documentID := 1
	got, err := service.UpdateMySettings(ctx, 1, &dto.UpdateUserSettingsRequest{
		ThermalPrinterID:  &thermalID,
		DocumentPrinterID: &documentID,
	})
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 2 {
		t.Fatalf("expected thermal printer 2, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 1 {
		t.Fatalf("expected document printer 1, got %v", got.DocumentPrinterID)
	}

	got, err = service.UpdateMySettings(ctx, 1, &dto.UpdateUserSettingsRequest{})
	if err != nil {
		t.Fatalf("reset to auto: %v", err)
	}
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 4 {
		t.Fatalf("expected auto thermal printer 4, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 3 {
		t.Fatalf("expected auto document printer 3, got %v", got.DocumentPrinterID)
	}
}

func TestUpdateUserSettingsRejectsWrongPrinterType(t *testing.T) {
	ctx := context.Background()
	service := newSettingsTestService()

	documentID := 1
	if _, err := service.UpdateMySettings(ctx, 1, &dto.UpdateUserSettingsRequest{
		ThermalPrinterID: &documentID,
	}); err == nil {
		t.Fatal("expected error for thermal printer with document type")
	}
	missing := 99
	if _, err := service.UpdateMySettings(ctx, 1, &dto.UpdateUserSettingsRequest{
		DocumentPrinterID: &missing,
	}); err == nil {
		t.Fatal("expected error for unknown printer")
	}
}
