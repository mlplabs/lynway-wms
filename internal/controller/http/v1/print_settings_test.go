package v1

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

type statusCoder interface {
	StatusCode() int
}

func TestMapPrintSettingsError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{name: "user not found", err: fmt.Errorf("user: %w", repository.ErrNotFound), want: http.StatusNotFound},
		{name: "invalid setting", err: fmt.Errorf("%w: bad state", printcfg.ErrInvalidSetting), want: http.StatusBadRequest},
		{name: "user scope unavailable", err: printcfg.ErrUserScopeUnavailable, want: http.StatusBadRequest},
		{name: "invalid kind", err: printcfg.ErrInvalidPrinterKind, want: http.StatusBadRequest},
		{name: "invalid type", err: printcfg.ErrInvalidPrintType, want: http.StatusBadRequest},
		{name: "printer not found", err: printcfg.ErrPrinterNotFound, want: http.StatusBadRequest},
		{name: "printer incompatible", err: printcfg.ErrPrinterIncompatible, want: http.StatusBadRequest},
		{name: "template not found", err: printcfg.ErrTemplateNotFound, want: http.StatusBadRequest},
		{name: "template incompatible", err: printcfg.ErrTemplateIncompatible, want: http.StatusBadRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := mapPrintSettingsError(tc.err)
			coder, ok := got.(statusCoder)
			if !ok {
				t.Fatalf("error %T does not expose status code", got)
			}
			if coder.StatusCode() != tc.want {
				t.Fatalf("status = %d, want %d", coder.StatusCode(), tc.want)
			}
		})
	}

	if got := mapPrintSettingsError(errors.New("boom")); got == nil {
		t.Fatal("expected wrapped internal error")
	} else if _, ok := got.(statusCoder); ok {
		t.Fatalf("internal error must not be mapped to client error: %T", got)
	}
}

func TestPrintSettingsPatchFromDTO(t *testing.T) {
	thermalID := 3
	templateID := 5
	patch := printSettingsPatchFromDTO(&dto.PrintSettingsPatch{
		Printers: &dto.PrintKindSettingsPatch{
			Thermal: &dto.PrintPrinterPatch{State: "set", PrinterID: &thermalID},
		},
		PrintTypes: map[string]dto.PrintTypePatch{
			"cell.label": {
				Printer:  &dto.PrintPrinterPatch{State: "auto"},
				Template: &dto.PrintTemplatePatch{State: "set", TemplateID: &templateID},
			},
			"document.a4": {
				Template: &dto.PrintTemplatePatch{State: "disabled"},
			},
		},
	})

	if len(patch.Printers) != 1 || patch.Printers[printcfg.Thermal].PrinterID == nil ||
		*patch.Printers[printcfg.Thermal].PrinterID != thermalID {
		t.Fatalf("printers patch = %+v", patch.Printers)
	}
	cell := patch.PrintTypes[printcfg.TypeCellLabel]
	if cell.Printer == nil || cell.Printer.State != printcfg.SettingAuto || cell.Printer.PrinterID != nil {
		t.Fatalf("cell printer patch = %+v", cell.Printer)
	}
	if cell.Template == nil || cell.Template.TemplateID == nil ||
		*cell.Template.TemplateID != templateID {
		t.Fatalf("cell template patch = %+v", cell.Template)
	}
	doc := patch.PrintTypes[printcfg.TypeDocument]
	if doc.Template == nil || doc.Template.State != printcfg.SettingDisabled {
		t.Fatalf("document template patch = %+v", doc.Template)
	}

	empty := printSettingsPatchFromDTO(nil)
	if len(empty.Printers) != 0 || len(empty.PrintTypes) != 0 {
		t.Fatalf("nil request must produce empty patch: %+v", empty)
	}
}
