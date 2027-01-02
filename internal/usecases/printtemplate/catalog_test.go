package printtemplate

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

type fakePrinters struct {
	printers []printcfg.Printer
}

func (f *fakePrinters) ListPrinters(context.Context) ([]printcfg.Printer, error) {
	return f.printers, nil
}

func TestCatalogAdapterAndResolvePrint(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore())
	tpl, err := svc.Create(ctx, Input{
		Name:      "Ячейка 58x40",
		PrintType: printcfg.TypeCellLabel,
		Body:      json.RawMessage(validLabelBody),
	}, nil)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}

	catalog := NewCatalog(svc)
	meta, err := catalog.GetTemplate(ctx, tpl.ID)
	if err != nil {
		t.Fatalf("catalog get: %v", err)
	}
	if meta.ID != tpl.ID || meta.PrintType != printcfg.TypeCellLabel || meta.Media != tpl.Media {
		t.Fatalf("catalog meta = %+v", meta)
	}
	if _, err := catalog.GetTemplate(ctx, 999); !errors.Is(err, printcfg.ErrTemplateNotFound) {
		t.Fatalf("expected printcfg.ErrTemplateNotFound, got %v", err)
	}

	settingsStore := workconfig.NewMemoryStore()
	settings := workconfig.NewService(settingsStore)
	common := workconfig.NewCommon(settingsStore)
	printers := &fakePrinters{printers: []printcfg.Printer{{
		ID:           1,
		Name:         "Thermal",
		Online:       true,
		Capabilities: printcfg.Capabilities{Kinds: []printcfg.PrinterKind{printcfg.Thermal}},
		LoadedMedia:  &printcfg.Media{Kind: printcfg.MediaLabel, WidthMM: 58, HeightMM: 40},
	}}}
	pc := printcfg.NewService(settings, common, catalog, printers)
	subject := workconfig.Subject{UserID: 1}

	// Без настройки print.template.<тип> печать требует выбрать шаблон.
	setup, err := pc.ResolvePrint(ctx, printcfg.Request{Subject: subject, Type: printcfg.TypeCellLabel})
	if err != nil {
		t.Fatalf("resolve without template: %v", err)
	}
	if setup.Status != printcfg.StatusNeedTemplate {
		t.Fatalf("status = %s, want need_template", setup.Status)
	}

	if err := common.SetBase(ctx, workconfig.Patch{
		printcfg.KeyTemplateForType(printcfg.TypeCellLabel): tpl.ID,
	}); err != nil {
		t.Fatalf("set base template: %v", err)
	}
	setup, err = pc.ResolvePrint(ctx, printcfg.Request{Subject: subject, Type: printcfg.TypeCellLabel})
	if err != nil {
		t.Fatalf("resolve with template: %v", err)
	}
	if setup.Status != printcfg.StatusReady || setup.TemplateID != tpl.ID {
		t.Fatalf("setup = %+v", setup)
	}
}
