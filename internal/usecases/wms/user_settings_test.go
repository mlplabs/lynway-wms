package wms

import (
	"testing"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func TestEffectiveUserSettingsDefaults(t *testing.T) {
	printers := []model.Printer{
		{Id: 1, Type: model.PrinterTypeDocument, IsOnline: false},
		{Id: 2, Type: model.PrinterTypeThermal, IsOnline: false},
		{Id: 3, Type: model.PrinterTypeDocument, IsOnline: true},
		{Id: 4, Type: model.PrinterTypeThermal, IsOnline: true},
	}

	got := effectiveUserSettings(nil, printers)
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 4 {
		t.Fatalf("expected default thermal printer 4, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 3 {
		t.Fatalf("expected default document printer 3, got %v", got.DocumentPrinterID)
	}

	docID := 1
	thermalID := 4
	got = effectiveUserSettings(&dbo.UserSettings{
		ThermalPrinterID:  &thermalID,
		DocumentPrinterID: &docID,
	}, printers)
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 4 {
		t.Fatalf("expected saved thermal printer 4, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 1 {
		t.Fatalf("expected saved document printer 1, got %v", got.DocumentPrinterID)
	}

	// Принтер неверного типа в настройках игнорируется и заменяется принтером по умолчанию.
	got = effectiveUserSettings(&dbo.UserSettings{
		ThermalPrinterID:  &docID,
		DocumentPrinterID: &thermalID,
	}, printers)
	if got.ThermalPrinterID == nil || *got.ThermalPrinterID != 4 {
		t.Fatalf("expected default thermal printer 4 for invalid saved value, got %v", got.ThermalPrinterID)
	}
	if got.DocumentPrinterID == nil || *got.DocumentPrinterID != 3 {
		t.Fatalf("expected default document printer 3 for invalid saved value, got %v", got.DocumentPrinterID)
	}
}

func TestValidatePrinterSelection(t *testing.T) {
	printers := []model.Printer{
		{Id: 1, Type: model.PrinterTypeThermal, IsOnline: true},
		{Id: 2, Type: model.PrinterTypeDocument, IsOnline: true},
	}

	if err := validatePrinterSelection(printers, nil, model.PrinterTypeThermal); err != nil {
		t.Fatalf("nil selection must be valid: %v", err)
	}
	if err := validatePrinterSelection(printers, ptrInt(1), model.PrinterTypeThermal); err != nil {
		t.Fatalf("valid selection: %v", err)
	}
	if err := validatePrinterSelection(printers, ptrInt(2), model.PrinterTypeThermal); err == nil {
		t.Fatal("expected type mismatch error")
	}
	if err := validatePrinterSelection(printers, ptrInt(99), model.PrinterTypeDocument); err == nil {
		t.Fatal("expected not found error")
	}
}

func ptrInt(v int) *int {
	return &v
}
