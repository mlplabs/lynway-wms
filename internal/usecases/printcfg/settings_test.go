package printcfg

import (
	"context"
	"errors"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

func updateBase(t *testing.T, svc *Service, patch SettingsPatch) *PrintSettings {
	t.Helper()
	settings, err := svc.UpdateBasePrintSettings(context.Background(), patch)
	if err != nil {
		t.Fatalf("update base settings: %v", err)
	}
	return settings
}

func updateUser(t *testing.T, svc *Service, userID int, patch SettingsPatch) *PrintSettings {
	t.Helper()
	settings, err := svc.UpdateUserPrintSettings(context.Background(), userID, patch)
	if err != nil {
		t.Fatalf("update user settings: %v", err)
	}
	return settings
}

func printTypeSettings(t *testing.T, settings *PrintSettings, printType PrintType) PrintTypeSettings {
	t.Helper()
	for _, item := range settings.PrintTypes {
		if item.PrintType == printType {
			return item
		}
	}
	t.Fatalf("print type %s not found in settings", printType)
	return PrintTypeSettings{}
}

func TestBasePrintSettingsStates(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		documentPrinter(2, true, a4Media()),
	)

	settings, err := svc.GetBasePrintSettings(ctx)
	if err != nil {
		t.Fatalf("get base settings: %v", err)
	}
	if settings.Scope != "base" || settings.UserID != 0 {
		t.Fatalf("scope = %q user = %d", settings.Scope, settings.UserID)
	}
	if len(settings.PrintTypes) != len(AllPrintTypes()) {
		t.Fatalf("print types len = %d", len(settings.PrintTypes))
	}

	thermal := settings.Printers[Thermal]
	if thermal.Own.State != SettingUnset {
		t.Fatalf("thermal own = %+v", thermal.Own)
	}
	if thermal.Effective.State != SettingAuto || thermal.Effective.Source != SourceAuto ||
		thermal.Effective.PrinterID == nil || *thermal.Effective.PrinterID != 1 ||
		thermal.Status != PrinterStatusOK {
		t.Fatalf("thermal effective = %+v, status = %s", thermal.Effective, thermal.Status)
	}

	cell := printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Own.State != SettingSet || cell.Template.Own.TemplateID == nil ||
		*cell.Template.Own.TemplateID != 1 {
		t.Fatalf("cell template own = %+v", cell.Template.Own)
	}
	if cell.Template.Effective.State != SettingSet || cell.Template.Effective.Source != SourceBase ||
		cell.Template.Status != TemplateStatusOK {
		t.Fatalf("cell template = %+v", cell.Template)
	}
	if cell.Printer.Own.State != SettingUnset || cell.Printer.Effective.State != SettingAuto ||
		cell.Printer.Effective.PrinterID == nil || *cell.Printer.Effective.PrinterID != 1 {
		t.Fatalf("cell printer = %+v", cell.Printer)
	}
	if cell.Status != StatusReady {
		t.Fatalf("cell status = %s, reason = %s", cell.Status, cell.Reason)
	}

	// Тип без базового шаблона показывает проблему рядом с шаблоном.
	item := printTypeSettings(t, settings, TypeItemLabel)
	if item.Template.Own.State != SettingUnset || item.Template.Effective.State != SettingUnset ||
		item.Template.Effective.Source != SourceNone ||
		item.Template.Status != TemplateStatusNeedTemplate {
		t.Fatalf("item template = %+v", item.Template)
	}
	if item.Status != StatusNeedTemplate {
		t.Fatalf("item status = %s", item.Status)
	}
}

func TestUpdateBasePrintSettingsAppliesAndResets(t *testing.T) {
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
		documentPrinter(3, true, a4Media()),
	)
	thermalOne := 1
	settings := updateBase(t, svc, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal: {State: SettingSet, PrinterID: &thermalOne},
		},
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {
				Printer:  &PrinterPatch{State: SettingAuto},
				Template: &TemplatePatch{State: SettingDisabled},
			},
		},
	})

	thermal := settings.Printers[Thermal]
	if thermal.Own.State != SettingSet || thermal.Own.PrinterID == nil || *thermal.Own.PrinterID != 1 ||
		thermal.Effective.State != SettingSet || thermal.Effective.Source != SourceBase ||
		thermal.Status != PrinterStatusOK {
		t.Fatalf("thermal after set = %+v", thermal)
	}

	cell := printTypeSettings(t, settings, TypeCellLabel)
	if cell.Printer.Own.State != SettingAuto || cell.Printer.Effective.State != SettingAuto ||
		cell.Printer.Effective.Source != SourceBase || cell.Printer.Effective.PrinterID != nil ||
		cell.Printer.Status != PrinterStatusNeedPrinter {
		t.Fatalf("cell printer after auto = %+v", cell.Printer)
	}
	if cell.Template.Own.State != SettingDisabled || cell.Template.Effective.State != SettingDisabled ||
		cell.Template.Effective.Source != SourceBase || cell.Template.Status != TemplateStatusDisabled ||
		cell.Status != StatusNeedTemplate {
		t.Fatalf("cell template after disabled = %+v, overall = %s", cell.Template, cell.Status)
	}

	// Возвращаем шаблон, снимаем переопределения принтера.
	templateOne := 1
	settings = updateBase(t, svc, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal: {State: SettingUnset},
		},
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {
				Printer:  &PrinterPatch{State: SettingUnset},
				Template: &TemplatePatch{State: SettingSet, TemplateID: &templateOne},
			},
		},
	})
	if settings.Printers[Thermal].Own.State != SettingUnset {
		t.Fatalf("thermal own after reset = %+v", settings.Printers[Thermal].Own)
	}
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Printer.Own.State != SettingUnset || cell.Printer.Effective.State != SettingAuto ||
		cell.Printer.Effective.Source != SourceAuto || cell.Printer.Status != PrinterStatusNeedPrinter {
		t.Fatalf("cell printer after reset = %+v", cell.Printer)
	}
	if cell.Template.Own.State != SettingSet || cell.Template.Status != TemplateStatusOK {
		t.Fatalf("cell template after restore = %+v", cell.Template)
	}
}

func TestUpdateBasePrintSettingsValidatesBeforeApplying(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		documentPrinter(2, true, a4Media()),
	)
	thermalOne := 1
	docTwo := 2
	docTemplate := 4
	missing := 999

	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal: {State: SettingSet, PrinterID: &docTwo},
		},
	}); !errors.Is(err, ErrPrinterIncompatible) {
		t.Fatalf("expected ErrPrinterIncompatible, got %v", err)
	}
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal: {State: SettingSet, PrinterID: &missing},
		},
	}); !errors.Is(err, ErrPrinterNotFound) {
		t.Fatalf("expected ErrPrinterNotFound, got %v", err)
	}
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &docTemplate}},
		},
	}); !errors.Is(err, ErrTemplateIncompatible) {
		t.Fatalf("expected ErrTemplateIncompatible, got %v", err)
	}
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &missing}},
		},
	}); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Printer: &PrinterPatch{State: SettingDisabled}},
		},
	}); !errors.Is(err, ErrInvalidSetting) {
		t.Fatalf("expected ErrInvalidSetting, got %v", err)
	}
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			PrintType("unknown"): {Printer: &PrinterPatch{State: SettingAuto}},
		},
	}); !errors.Is(err, ErrInvalidPrintType) {
		t.Fatalf("expected ErrInvalidPrintType, got %v", err)
	}

	// Ошибка в одной части патча не должна применяться наполовину.
	if _, err := svc.UpdateBasePrintSettings(ctx, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal: {State: SettingSet, PrinterID: &thermalOne},
		},
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &docTemplate}},
		},
	}); err == nil {
		t.Fatal("expected validation error")
	}
	settings, err := svc.GetBasePrintSettings(ctx)
	if err != nil {
		t.Fatalf("get base settings: %v", err)
	}
	if settings.Printers[Thermal].Own.State != SettingUnset {
		t.Fatalf("invalid patch must not be applied, thermal own = %+v", settings.Printers[Thermal].Own)
	}
}

func TestUserPrintSettingsInheritanceAndExplicitValues(t *testing.T) {
	ctx := context.Background()
	svc, _, common, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
		documentPrinter(3, true, a4Media()),
	)
	userID := 7

	// База задаёт принтер вида, а пользователь наследует его без override.
	thermalOne := 1
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyPrinterForKind(Thermal): thermalOne,
	}); err != nil {
		t.Fatalf("set base printer: %v", err)
	}

	settings, err := svc.GetUserPrintSettings(ctx, userID)
	if err != nil {
		t.Fatalf("get user settings: %v", err)
	}
	if settings.Scope != "user" || settings.UserID != userID {
		t.Fatalf("scope = %q user = %d", settings.Scope, settings.UserID)
	}
	thermal := settings.Printers[Thermal]
	if thermal.Own.State != SettingUnset || thermal.Effective.State != SettingSet ||
		thermal.Effective.Source != SourceBase || thermal.Effective.PrinterID == nil ||
		*thermal.Effective.PrinterID != 1 {
		t.Fatalf("inherited thermal = %+v", thermal)
	}

	// Явный auto в пользовательском слое останавливает fallback на принтер вида из базы.
	docThree := 3
	settings = updateUser(t, svc, userID, SettingsPatch{
		Printers: map[PrinterKind]PrinterPatch{
			Thermal:  {State: SettingAuto},
			Document: {State: SettingSet, PrinterID: &docThree},
		},
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {
				Printer:  &PrinterPatch{State: SettingAuto},
				Template: &TemplatePatch{State: SettingDisabled},
			},
		},
	})

	thermal = settings.Printers[Thermal]
	if thermal.Own.State != SettingAuto || thermal.Effective.State != SettingAuto ||
		thermal.Effective.Source != SourceUser || thermal.Effective.PrinterID != nil ||
		thermal.Status != PrinterStatusNeedPrinter {
		t.Fatalf("explicit auto thermal = %+v", thermal)
	}
	document := settings.Printers[Document]
	if document.Own.State != SettingSet || document.Own.PrinterID == nil || *document.Own.PrinterID != 3 ||
		document.Effective.Source != SourceUser || document.Status != PrinterStatusOK {
		t.Fatalf("document = %+v", document)
	}

	cell := printTypeSettings(t, settings, TypeCellLabel)
	if cell.Printer.Own.State != SettingAuto || cell.Printer.Effective.State != SettingAuto ||
		cell.Printer.Effective.Source != SourceUser || cell.Printer.Status != PrinterStatusNeedPrinter {
		t.Fatalf("cell printer = %+v", cell.Printer)
	}
	if cell.Template.Own.State != SettingDisabled || cell.Template.Effective.State != SettingDisabled ||
		cell.Template.Effective.Source != SourceUser ||
		cell.Template.Status != TemplateStatusDisabled || cell.Status != StatusNeedTemplate {
		t.Fatalf("cell template = %+v overall = %s", cell.Template, cell.Status)
	}

	// Сброс шаблона возвращает наследование из базы.
	settings = updateUser(t, svc, userID, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingUnset}},
		},
	})
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Own.State != SettingUnset || cell.Template.Effective.State != SettingSet ||
		cell.Template.Effective.Source != SourceBase ||
		cell.Template.Effective.TemplateID == nil || *cell.Template.Effective.TemplateID != 1 ||
		cell.Template.Status != TemplateStatusOK {
		t.Fatalf("cell template after unset = %+v", cell.Template)
	}

	// Пользовательский шаблон, отличный от унаследованного, сохраняется как set.
	cellTemplate := 2
	settings = updateUser(t, svc, userID, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &cellTemplate}},
		},
	})
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Own.State != SettingSet || cell.Template.Own.TemplateID == nil ||
		*cell.Template.Own.TemplateID != 2 || cell.Template.Effective.TemplateID == nil ||
		*cell.Template.Effective.TemplateID != 2 || cell.Template.Effective.Source != SourceUser {
		t.Fatalf("cell template = %+v", cell.Template)
	}

	// Значение, совпадающее с унаследованным, снимает пользовательский override.
	settings = updateUser(t, svc, userID, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &cellTemplate}},
		},
	})
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Own.State != SettingSet {
		t.Fatalf("cell template own = %+v", cell.Template.Own)
	}
	baseTemplate := 1
	settings = updateUser(t, svc, userID, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &baseTemplate}},
		},
	})
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Own.State != SettingUnset || cell.Template.Effective.Source != SourceBase {
		t.Fatalf("equal inherited value must remove override, got %+v", cell.Template)
	}
}

func TestUserPrintSettingsRequireUserAndValidate(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(thermalPrinter(1, true, labelMedia(58, 40)))

	if _, err := svc.GetUserPrintSettings(ctx, 0); !errors.Is(err, ErrInvalidSetting) {
		t.Fatalf("expected ErrInvalidSetting, got %v", err)
	}
	if _, err := svc.UpdateUserPrintSettings(ctx, 0, SettingsPatch{}); !errors.Is(err, ErrInvalidSetting) {
		t.Fatalf("expected ErrInvalidSetting, got %v", err)
	}

	docID := 4
	if _, err := svc.UpdateUserPrintSettings(ctx, 5, SettingsPatch{
		PrintTypes: map[PrintType]PrintTypePatch{
			TypeCellLabel: {Template: &TemplatePatch{State: SettingSet, TemplateID: &docID}},
		},
	}); !errors.Is(err, ErrTemplateIncompatible) {
		t.Fatalf("expected ErrTemplateIncompatible, got %v", err)
	}
}

func TestPrintSettingsReportBrokenReferencesAndMismatches(t *testing.T) {
	ctx := context.Background()
	svc, _, common, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		documentPrinter(2, true, a4Media()),
	)

	missingTemplate := 999
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): missingTemplate,
	}); err != nil {
		t.Fatalf("set base template: %v", err)
	}
	settings, err := svc.GetBasePrintSettings(ctx)
	if err != nil {
		t.Fatalf("broken template must not fail settings read: %v", err)
	}
	cell := printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Status != TemplateStatusNotFound || cell.Status != StatusTemplateUnavailable {
		t.Fatalf("missing template = %+v, overall = %s", cell.Template, cell.Status)
	}

	wrongTemplate := 4
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): wrongTemplate,
	}); err != nil {
		t.Fatalf("set base wrong template: %v", err)
	}
	settings, err = svc.GetBasePrintSettings(ctx)
	if err != nil {
		t.Fatalf("get base settings: %v", err)
	}
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Template.Status != TemplateStatusTypeMismatch || cell.Status != StatusTemplateUnavailable {
		t.Fatalf("wrong template = %+v, overall = %s", cell.Template, cell.Status)
	}

	// Ссылка на удалённый принтер не подменяется другим.
	missingPrinter := 999
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): 1,
		KeyPrinterForKind(Thermal):        missingPrinter,
		KeyPrinterForType(TypeCellLabel):  missingPrinter,
	}); err != nil {
		t.Fatalf("set base printer: %v", err)
	}
	settings, err = svc.GetBasePrintSettings(ctx)
	if err != nil {
		t.Fatalf("get base settings: %v", err)
	}
	thermal := settings.Printers[Thermal]
	if thermal.Status != PrinterStatusNotFound ||
		thermal.Effective.PrinterID == nil || *thermal.Effective.PrinterID != 999 {
		t.Fatalf("missing printer kind = %+v", thermal)
	}
	cell = printTypeSettings(t, settings, TypeCellLabel)
	if cell.Printer.Status != PrinterStatusNotFound ||
		cell.Printer.Effective.PrinterID == nil || *cell.Printer.Effective.PrinterID != 999 ||
		cell.Status != StatusPrinterUnavailable {
		t.Fatalf("missing printer type = %+v overall = %s", cell.Printer, cell.Status)
	}
}
