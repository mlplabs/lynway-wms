package printcfg

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

type fakeTemplates struct {
	byID map[int]Template
}

func (f *fakeTemplates) GetTemplate(_ context.Context, id int) (*Template, error) {
	template, ok := f.byID[id]
	if !ok {
		return nil, fmt.Errorf("%w: %d", ErrTemplateNotFound, id)
	}
	return &template, nil
}

type fakePrinters struct {
	printers []Printer
	err      error
}

func (f *fakePrinters) ListPrinters(context.Context) ([]Printer, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.printers, nil
}

func thermalPrinter(id int, online bool, media *Media) Printer {
	return Printer{
		ID:           id,
		Name:         fmt.Sprintf("Thermal %d", id),
		Online:       online,
		Capabilities: Capabilities{Kinds: []PrinterKind{Thermal}},
		LoadedMedia:  media,
	}
}

func documentPrinter(id int, online bool, media *Media) Printer {
	return Printer{
		ID:           id,
		Name:         fmt.Sprintf("Document %d", id),
		Online:       online,
		Capabilities: Capabilities{Kinds: []PrinterKind{Document}},
		LoadedMedia:  media,
	}
}

func labelMedia(w, h float64) *Media {
	return &Media{Kind: MediaLabel, WidthMM: w, HeightMM: h}
}

func a4Media() *Media {
	return &Media{Kind: MediaDocument, WidthMM: 210, HeightMM: 297}
}

func newTestService(printers ...Printer) (*Service, *workconfig.Service, *workconfig.Common, *fakeTemplates) {
	store := workconfig.NewMemoryStore()
	settings := workconfig.NewService(store)
	common := workconfig.NewCommon(store)
	if err := common.SetBase(context.Background(), workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): 1,
		KeyTemplateForType(TypeDocument):  4,
	}); err != nil {
		panic(err)
	}
	templates := &fakeTemplates{
		byID: map[int]Template{
			1: {ID: 1, PrintType: TypeCellLabel, Media: Media{Kind: MediaLabel, WidthMM: 58, HeightMM: 40}},
			2: {ID: 2, PrintType: TypeCellLabel, Media: Media{Kind: MediaLabel, WidthMM: 58, HeightMM: 40}},
			3: {ID: 3, PrintType: TypeItemLabel, Media: Media{Kind: MediaLabel, WidthMM: 58, HeightMM: 40}},
			4: {ID: 4, PrintType: TypeDocument, Media: Media{Kind: MediaDocument, WidthMM: 210, HeightMM: 297}},
		},
	}
	svc := NewService(settings, templates, &fakePrinters{printers: printers})
	return svc, settings, common, templates
}

func TestResolvePrintConfiguredTemplateAndSinglePrinter(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		documentPrinter(2, true, a4Media()),
	)

	setup, err := svc.ResolvePrint(ctx, Request{
		Subject: workconfig.Subject{UserID: 1},
		Type:    TypeCellLabel,
	})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if setup.Status != StatusReady {
		t.Fatalf("status = %s, reason = %s", setup.Status, setup.Reason)
	}
	if setup.TemplateID != 1 {
		t.Fatalf("template id = %d, want 1", setup.TemplateID)
	}
	if setup.PrinterID == nil || *setup.PrinterID != 1 {
		t.Fatalf("printer id = %v, want 1", setup.PrinterID)
	}

	docSetup, err := svc.ResolvePrint(ctx, Request{
		Subject: workconfig.Subject{UserID: 1},
		Type:    TypeDocument,
	})
	if err != nil {
		t.Fatalf("setup document: %v", err)
	}
	if docSetup.Status != StatusReady || docSetup.TemplateID != 4 || docSetup.PrinterID == nil || *docSetup.PrinterID != 2 {
		t.Fatalf("unexpected document setup: %+v", docSetup)
	}
}

func TestResolvePrintNeedPrinterForMultipleThermalAndRememberChoice(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
	)
	subject := workconfig.Subject{UserID: 1}

	setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if setup.Status != StatusNeedPrinter {
		t.Fatalf("status = %s, want need_printer", setup.Status)
	}
	if setup.PrinterID != nil {
		t.Fatalf("printer id must stay nil, got %v", setup.PrinterID)
	}
	if len(setup.PrinterOptions) != 2 {
		t.Fatalf("options = %+v", setup.PrinterOptions)
	}

	if err := svc.RememberPrinter(ctx, subject, TypeCellLabel, 2); err != nil {
		t.Fatalf("remember printer: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup after remember: %v", err)
	}
	if setup.Status != StatusReady || setup.PrinterID == nil || *setup.PrinterID != 2 {
		t.Fatalf("unexpected setup after remember: %+v", setup)
	}

	// Explicit request overrides the remembered assignment.
	explicit := 1
	setup, err = svc.ResolvePrint(ctx, Request{
		Subject:   subject,
		Type:      TypeCellLabel,
		PrinterID: &explicit,
	})
	if err != nil {
		t.Fatalf("setup explicit: %v", err)
	}
	if setup.Status != StatusReady || setup.PrinterID == nil || *setup.PrinterID != 1 {
		t.Fatalf("unexpected explicit setup: %+v", setup)
	}
}

func TestResolvePrintTypePrinterOverridesKindPrinterAndExplicitAutoStopsFallback(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
	)
	subject := workconfig.Subject{UserID: 1}

	thermalID := 1
	if err := svc.SetUserPrinter(ctx, 1, Thermal, &thermalID); err != nil {
		t.Fatalf("set user printer: %v", err)
	}
	setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if setup.Status != StatusReady || setup.PrinterID == nil || *setup.PrinterID != 1 {
		t.Fatalf("kind printer setup = %+v", setup)
	}

	if err := svc.RememberPrinter(ctx, subject, TypeCellLabel, 2); err != nil {
		t.Fatalf("remember type printer: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	if setup.Status != StatusReady || setup.PrinterID == nil || *setup.PrinterID != 2 {
		t.Fatalf("type printer setup = %+v", setup)
	}

	// Explicit auto for the type must not fall through to the kind printer.
	if err := svc.SetPrintTypePrinter(ctx, subject, TypeCellLabel, nil); err != nil {
		t.Fatalf("set explicit auto: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup auto: %v", err)
	}
	if setup.Status != StatusNeedPrinter || setup.PrinterID != nil {
		t.Fatalf("explicit auto setup = %+v", setup)
	}

	if err := svc.ResetPrintTypePrinter(ctx, subject, TypeCellLabel); err != nil {
		t.Fatalf("reset type printer: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup reset: %v", err)
	}
	if setup.Status != StatusReady || setup.PrinterID == nil || *setup.PrinterID != 1 {
		t.Fatalf("reset setup = %+v", setup)
	}
}

func TestRememberPrinterUsesZoneContext(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
	)
	zoneID := 7
	zoneSubject := workconfig.Subject{UserID: 1, ZoneID: &zoneID}

	if err := svc.RememberPrinter(ctx, zoneSubject, TypeCellLabel, 2); err != nil {
		t.Fatalf("remember printer in zone: %v", err)
	}

	zoneSetup, err := svc.ResolvePrint(ctx, Request{Subject: zoneSubject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("zone setup: %v", err)
	}
	if zoneSetup.Status != StatusReady || zoneSetup.PrinterID == nil || *zoneSetup.PrinterID != 2 {
		t.Fatalf("unexpected zone setup: %+v", zoneSetup)
	}

	userSetup, err := svc.ResolvePrint(ctx, Request{
		Subject: workconfig.Subject{UserID: 1},
		Type:    TypeCellLabel,
	})
	if err != nil {
		t.Fatalf("user setup: %v", err)
	}
	if userSetup.Status != StatusNeedPrinter {
		t.Fatalf("user context must stay ambiguous, got %+v", userSetup)
	}
}

func TestResolvePrintDoesNotSubstituteUnavailableOrMismatchedPrinter(t *testing.T) {
	ctx := context.Background()
	svc, _, common, _ := newTestService(
		thermalPrinter(1, false, labelMedia(58, 40)),
		thermalPrinter(2, true, labelMedia(58, 40)),
		documentPrinter(3, true, a4Media()),
	)
	subject := workconfig.Subject{UserID: 1}

	offlineID := 1
	if err := svc.SetUserPrinter(ctx, 1, Thermal, &offlineID); err != nil {
		t.Fatalf("set user printer: %v", err)
	}
	setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup offline: %v", err)
	}
	if setup.Status != StatusPrinterUnavailable {
		t.Fatalf("status = %s, want printer_unavailable", setup.Status)
	}
	if setup.PrinterID == nil || *setup.PrinterID != 1 {
		t.Fatalf("printer must stay 1, got %v", setup.PrinterID)
	}

	// Wrong printer kind configured in base must report mismatch, not switch to 2.
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyPrinterForKind(Thermal): 3,
	}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if err := svc.ResetUserPrinter(ctx, 1, Thermal); err != nil {
		t.Fatalf("reset user printer: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup mismatch kind: %v", err)
	}
	if setup.Status != StatusMismatch {
		t.Fatalf("status = %s, want mismatch", setup.Status)
	}
	if setup.PrinterID == nil || *setup.PrinterID != 3 {
		t.Fatalf("printer must stay 3, got %v", setup.PrinterID)
	}
}

func TestResolvePrintMediaStates(t *testing.T) {
	ctx := context.Background()
	subject := workconfig.Subject{UserID: 1}

	t.Run("unknown media", func(t *testing.T) {
		svc, _, _, _ := newTestService(thermalPrinter(1, true, nil))
		setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if setup.Status != StatusNeedMedia {
			t.Fatalf("status = %s, want need_media", setup.Status)
		}
		if setup.PrinterID == nil || *setup.PrinterID != 1 {
			t.Fatalf("printer id = %v", setup.PrinterID)
		}
	})

	t.Run("media mismatch", func(t *testing.T) {
		svc, _, _, _ := newTestService(thermalPrinter(1, true, labelMedia(50, 30)))
		setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if setup.Status != StatusMismatch {
			t.Fatalf("status = %s, want mismatch", setup.Status)
		}
		if setup.PrinterID == nil || *setup.PrinterID != 1 {
			t.Fatalf("printer id = %v", setup.PrinterID)
		}
	})

	t.Run("document media matches", func(t *testing.T) {
		svc, _, _, _ := newTestService(documentPrinter(1, true, a4Media()))
		setup, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeDocument})
		if err != nil {
			t.Fatalf("setup: %v", err)
		}
		if setup.Status != StatusReady {
			t.Fatalf("status = %s, want ready", setup.Status)
		}
	})
}

func TestResolvePrintTemplateResolution(t *testing.T) {
	ctx := context.Background()
	svc, _, common, _ := newTestService(
		thermalPrinter(1, true, labelMedia(58, 40)),
	)
	subject := workconfig.Subject{UserID: 1}

	// Explicit template overrides the configured base template.
	explicit := 2
	setup, err := svc.ResolvePrint(ctx, Request{
		Subject:    subject,
		Type:       TypeCellLabel,
		TemplateID: &explicit,
	})
	if err != nil {
		t.Fatalf("setup explicit template: %v", err)
	}
	if setup.Status != StatusReady || setup.TemplateID != 2 {
		t.Fatalf("setup = %+v", setup)
	}

	// Missing explicit template is an error.
	missing := 999
	if _, err := svc.ResolvePrint(ctx, Request{
		Subject:    subject,
		Type:       TypeCellLabel,
		TemplateID: &missing,
	}); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound, got %v", err)
	}

	// Broken template setting must not silently fall back.
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): 999,
	}); err != nil {
		t.Fatalf("set base: %v", err)
	}
	if _, err := svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel}); !errors.Is(err, ErrTemplateNotFound) {
		t.Fatalf("expected ErrTemplateNotFound for broken setting, got %v", err)
	}

	// Template of another type is rejected.
	if err := common.SetBase(ctx, workconfig.Patch{
		KeyTemplateForType(TypeCellLabel): 1,
	}); err != nil {
		t.Fatalf("restore base: %v", err)
	}
	if err := svc.SetPrintTypeTemplate(ctx, subject, TypeCellLabel, &explicit); err != nil {
		t.Fatalf("set template: %v", err)
	}
	wrongType := 4
	if err := svc.SetPrintTypeTemplate(ctx, subject, TypeCellLabel, &wrongType); err == nil {
		t.Fatal("expected template type mismatch on set")
	}
	if err := svc.ResetPrintTypeTemplate(ctx, subject, TypeCellLabel); err != nil {
		t.Fatalf("reset template: %v", err)
	}

	// Explicit null setting disables the template and does not fall back to base.
	if err := svc.SetPrintTypeTemplate(ctx, subject, TypeCellLabel, nil); err != nil {
		t.Fatalf("set null template: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup null template: %v", err)
	}
	if setup.Status != StatusNeedTemplate || setup.TemplateID != 0 {
		t.Fatalf("setup null template = %+v", setup)
	}
	if err := svc.ResetPrintTypeTemplate(ctx, subject, TypeCellLabel); err != nil {
		t.Fatalf("reset null template: %v", err)
	}

	// Missing base template yields need_template status, not an error.
	if err := common.ResetBase(ctx, KeyTemplateForType(TypeCellLabel)); err != nil {
		t.Fatalf("reset base template: %v", err)
	}
	setup, err = svc.ResolvePrint(ctx, Request{Subject: subject, Type: TypeCellLabel})
	if err != nil {
		t.Fatalf("setup need template: %v", err)
	}
	if setup.Status != StatusNeedTemplate || setup.TemplateID != 0 {
		t.Fatalf("setup = %+v", setup)
	}
}

func TestUserPrinterSettings(t *testing.T) {
	ctx := context.Background()
	svc, _, _, _ := newTestService(
		thermalPrinter(1, false, nil),
		thermalPrinter(2, true, nil),
		documentPrinter(3, true, nil),
	)

	// Defaults are inferred when no overrides exist.
	settings, err := svc.GetUserSettings(ctx, 1)
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if settings.ThermalPrinterID == nil || *settings.ThermalPrinterID != 2 {
		t.Fatalf("default thermal = %v, want 2", settings.ThermalPrinterID)
	}
	if settings.DocumentPrinterID == nil || *settings.DocumentPrinterID != 3 {
		t.Fatalf("default document = %v, want 3", settings.DocumentPrinterID)
	}

	if err := svc.SetUserPrinter(ctx, 1, Thermal, nil); err != nil {
		t.Fatalf("set auto printer: %v", err)
	}
	if err := svc.SetUserPrinter(ctx, 1, Thermal, nil); err != nil {
		t.Fatalf("set auto printer again: %v", err)
	}
	bad := 3
	if err := svc.SetUserPrinter(ctx, 1, Thermal, &bad); !errors.Is(err, ErrPrinterIncompatible) {
		t.Fatalf("expected incompatible error, got %v", err)
	}
	missing := 99
	if err := svc.SetUserPrinter(ctx, 1, Thermal, &missing); !errors.Is(err, ErrPrinterNotFound) {
		t.Fatalf("expected not found error, got %v", err)
	}

	thermalID := 1
	docID := 3
	settings, err = svc.UpdateUserSettings(ctx, 1, &thermalID, &docID)
	if err != nil {
		t.Fatalf("update settings: %v", err)
	}
	if settings.ThermalPrinterID == nil || *settings.ThermalPrinterID != 1 {
		t.Fatalf("thermal = %v, want 1", settings.ThermalPrinterID)
	}
	if settings.DocumentPrinterID == nil || *settings.DocumentPrinterID != 3 {
		t.Fatalf("document = %v, want 3", settings.DocumentPrinterID)
	}

	// nil means explicit auto, so the default printer is selected again.
	settings, err = svc.UpdateUserSettings(ctx, 1, nil, &docID)
	if err != nil {
		t.Fatalf("update to auto: %v", err)
	}
	if settings.ThermalPrinterID == nil || *settings.ThermalPrinterID != 2 {
		t.Fatalf("auto thermal = %v, want 2", settings.ThermalPrinterID)
	}

	// Zero config mode validates but does not persist.
	zero, err := svc.UpdateUserSettings(ctx, 0, &thermalID, &docID)
	if err != nil {
		t.Fatalf("zero config update: %v", err)
	}
	if zero.ThermalPrinterID == nil || *zero.ThermalPrinterID != 2 {
		t.Fatalf("zero config thermal = %v", zero.ThermalPrinterID)
	}
}

func TestSetUserPrinterZeroConfigDoesNotWrite(t *testing.T) {
	ctx := context.Background()
	svc, settings, _, _ := newTestService(thermalPrinter(1, true, nil))
	printerID := 1
	if err := svc.SetUserPrinter(ctx, 0, Thermal, &printerID); err != nil {
		t.Fatalf("set user printer: %v", err)
	}
	snapshot, err := settings.Resolve(ctx, workconfig.Subject{UserID: 0})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if snapshot.Has(KeyPrinterForKind(Thermal)) {
		t.Fatal("zero config must not persist user overrides")
	}
}
