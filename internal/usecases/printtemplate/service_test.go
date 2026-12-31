package printtemplate

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
)

const validLabelBody = `{
	"name": "Тестовая этикетка",
	"width_mm": 58,
	"height_mm": 40,
	"elements": [
		{"type": "rect", "x": 1, "y": 1, "w": 56, "h": 38},
		{"type": "text", "x": 3, "y": 3, "w": 52, "h": 8, "value": "{{.Title}}"}
	]
}`

const validA4Body = `{
	"name": "Документ A4",
	"orientation": "P",
	"elements": [
		{"type": "text", "x": 20, "y": 20, "w": 170, "h": 12, "value": "{{.Title}}"}
	]
}`

func TestTemplateCRUDAndOverwrite(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore())
	createdBy := 7
	updatedBy := 9

	created, err := svc.Create(ctx, Input{
		Name:      "  Ячейка 58x40  ",
		PrintType: printcfg.TypeCellLabel,
		Body:      json.RawMessage(validLabelBody),
	}, &createdBy)
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("created id = %d, want 1", created.ID)
	}
	if created.Name != "Ячейка 58x40" {
		t.Fatalf("created name = %q", created.Name)
	}
	if created.Media.Kind != printcfg.MediaLabel || created.Media.WidthMM != 58 || created.Media.HeightMM != 40 {
		t.Fatalf("created media = %+v", created.Media)
	}
	if created.CreatedBy == nil || *created.CreatedBy != 7 {
		t.Fatalf("created_by = %v", created.CreatedBy)
	}
	if created.UpdatedBy == nil || *created.UpdatedBy != 7 {
		t.Fatalf("updated_by = %v", created.UpdatedBy)
	}
	if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
		t.Fatal("timestamps must be set")
	}

	updatedBody := `{
		"name": "Ячейка 60x40",
		"width_mm": 60,
		"height_mm": 40,
		"elements": [
			{"type": "text", "x": 2, "y": 2, "w": 56, "h": 8, "value": "{{.Code}}"}
		]
	}`
	updated, err := svc.Update(ctx, created.ID, Input{
		Name:      "Ячейка 60x40",
		PrintType: printcfg.TypeCellLabel,
		Body:      json.RawMessage(updatedBody),
	}, &updatedBy)
	if err != nil {
		t.Fatalf("update template: %v", err)
	}
	if updated.ID != created.ID {
		t.Fatalf("updated id = %d, want %d", updated.ID, created.ID)
	}
	if updated.Name != "Ячейка 60x40" || updated.Media.WidthMM != 60 {
		t.Fatalf("updated = %+v", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) {
		t.Fatalf("created_at changed: %v -> %v", created.CreatedAt, updated.CreatedAt)
	}
	if updated.CreatedBy == nil || *updated.CreatedBy != 7 {
		t.Fatalf("created_by changed: %v", updated.CreatedBy)
	}
	if updated.UpdatedBy == nil || *updated.UpdatedBy != 9 {
		t.Fatalf("updated_by = %v", updated.UpdatedBy)
	}

	list, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("list templates: %v", err)
	}
	if len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list = %+v", list)
	}

	got, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get template: %v", err)
	}
	if got.Name != "Ячейка 60x40" {
		t.Fatalf("got = %+v", got)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete template: %v", err)
	}
	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
	if err := svc.Delete(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
	if _, err := svc.Update(ctx, created.ID, Input{
		Name:      "missing",
		PrintType: printcfg.TypeCellLabel,
		Body:      json.RawMessage(validLabelBody),
	}, nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound on missing update, got %v", err)
	}
}

func TestCreateValidation(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore())

	tests := []struct {
		name    string
		input   Input
		wantErr error
	}{
		{
			name: "empty name",
			input: Input{
				Name:      "   ",
				PrintType: printcfg.TypeCellLabel,
				Body:      json.RawMessage(validLabelBody),
			},
			wantErr: ErrInvalidName,
		},
		{
			name: "invalid print type",
			input: Input{
				Name:      "Bad",
				PrintType: printcfg.PrintType("unknown"),
				Body:      json.RawMessage(validLabelBody),
			},
			wantErr: ErrInvalidPrintType,
		},
		{
			name: "empty body",
			input: Input{
				Name:      "Empty",
				PrintType: printcfg.TypeCellLabel,
				Body:      json.RawMessage("  "),
			},
			wantErr: ErrValidation,
		},
		{
			name: "malformed body",
			input: Input{
				Name:      "Broken",
				PrintType: printcfg.TypeCellLabel,
				Body:      json.RawMessage(`{"width_mm": 58,`),
			},
			wantErr: ErrValidation,
		},
		{
			name: "label beyond edge",
			input: Input{
				Name:      "Overflow",
				PrintType: printcfg.TypeCellLabel,
				Body: json.RawMessage(`{
					"width_mm": 58,
					"height_mm": 40,
					"elements": [
						{"type": "text", "x": 50, "y": 35, "w": 20, "h": 10, "value": "x"}
					]
				}`),
			},
			wantErr: ErrValidation,
		},
		{
			name: "empty A4",
			input: Input{
				Name:      "Empty A4",
				PrintType: printcfg.TypeDocument,
				Body:      json.RawMessage(`{"orientation":"P","elements":[]}`),
			},
			wantErr: ErrValidation,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.Create(ctx, tc.input, nil)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected %v, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestA4MediaDependsOnOrientation(t *testing.T) {
	ctx := context.Background()
	svc := NewService(NewMemoryStore())

	portrait, err := svc.Create(ctx, Input{
		Name:      "Portrait",
		PrintType: printcfg.TypeDocument,
		Body:      json.RawMessage(validA4Body),
	}, nil)
	if err != nil {
		t.Fatalf("create portrait: %v", err)
	}
	if portrait.Media.Kind != printcfg.MediaDocument ||
		portrait.Media.WidthMM != 210 || portrait.Media.HeightMM != 297 {
		t.Fatalf("portrait media = %+v", portrait.Media)
	}

	landscapeBody := `{
		"orientation": "L",
		"elements": [
			{"type": "line", "x": 15, "y": 15, "w": 100, "h": 0}
		]
	}`
	landscape, err := svc.Create(ctx, Input{
		Name:      "Landscape",
		PrintType: printcfg.TypeDocument,
		Body:      json.RawMessage(landscapeBody),
	}, nil)
	if err != nil {
		t.Fatalf("create landscape: %v", err)
	}
	if landscape.Media.WidthMM != 297 || landscape.Media.HeightMM != 210 {
		t.Fatalf("landscape media = %+v", landscape.Media)
	}
}

func TestPreview(t *testing.T) {
	svc := NewService(NewMemoryStore())

	label, err := svc.Preview(printcfg.TypeCellLabel, json.RawMessage(validLabelBody))
	if err != nil {
		t.Fatalf("label preview: %v", err)
	}
	if label.Media.Kind != printcfg.MediaLabel || label.Media.WidthMM != 58 || label.Media.HeightMM != 40 {
		t.Fatalf("label preview media = %+v", label.Media)
	}
	if !strings.Contains(label.SVG, `xmlns="http://www.w3.org/2000/svg"`) ||
		!strings.Contains(label.SVG, `viewBox="0 0 58.00 40.00"`) {
		t.Fatalf("unexpected label SVG: %.200s", label.SVG)
	}

	doc, err := svc.Preview(printcfg.TypeDocument, json.RawMessage(validA4Body))
	if err != nil {
		t.Fatalf("A4 preview: %v", err)
	}
	if doc.Media.Kind != printcfg.MediaDocument || doc.Media.WidthMM != 210 || doc.Media.HeightMM != 297 {
		t.Fatalf("A4 preview media = %+v", doc.Media)
	}
	if !strings.Contains(doc.SVG, `viewBox="0 0 210.00 297.00"`) {
		t.Fatalf("unexpected A4 SVG: %.200s", doc.SVG)
	}

	if _, err := svc.Preview(printcfg.TypeCellLabel, json.RawMessage(`{"width_mm":58}`)); !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if _, err := svc.Preview(printcfg.PrintType("bad"), json.RawMessage(validLabelBody)); !errors.Is(err, ErrInvalidPrintType) {
		t.Fatalf("expected ErrInvalidPrintType, got %v", err)
	}
}
