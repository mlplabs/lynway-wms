package template

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateTemplate(t *testing.T) {
	tests := []struct {
		name        string
		tplJSON     string
		wantErr     bool
		errContains string
	}{
		{
			name: "valid 58x40 template with QR and EAN-13",
			tplJSON: `{
				"name": "Тестовая этикетка",
				"width_mm": 58,
				"height_mm": 40,
				"elements": [
					{"type": "text", "x": 2, "y": 2, "w": 54, "h": 6, "font_size": 8, "align": "L", "value": "{{.Title}}"},
					{"type": "ean_13", "x": 2, "y": 16, "w": 36, "h": 18, "value": "{{.EAN}}"},
					{"type": "qr", "x": 40, "y": 16, "w": 16, "h": 16, "ecc": "M", "value": "{{.QR}}"},
					{"type": "rect", "x": 1, "y": 1, "w": 56, "h": 38}
				]
			}`,
			wantErr: false,
		},
		{
			name:        "invalid JSON",
			tplJSON:     `{"width_mm": 58,`,
			wantErr:     true,
			errContains: "failed to parse JSON",
		},
		{
			name: "element extends beyond right and bottom edges",
			tplJSON: `{
				"width_mm": 58,
				"height_mm": 40,
				"elements": [
					{"type": "text", "x": 50, "y": 35, "w": 15, "h": 10, "value": "Тест"}
				]
			}`,
			wantErr:     true,
			errContains: "extends beyond right edge",
		},
		{
			name: "unknown type and invalid ECC",
			tplJSON: `{
				"width_mm": 58,
				"height_mm": 40,
				"elements": [
					{"type": "unknown_code", "x": 2, "y": 2, "w": 10, "h": 10, "value": "123"},
					{"type": "qr", "x": 15, "y": 2, "w": 15, "h": 15, "ecc": "X", "value": "https://example.com"}
				]
			}`,
			wantErr:     true,
			errContains: "unknown element type",
		},
		{
			name: "Go template syntax error",
			tplJSON: `{
				"width_mm": 58,
				"height_mm": 40,
				"elements": [
					{"type": "text", "x": 2, "y": 2, "w": 20, "h": 5, "value": "{{.Broken"}
				]
			}`,
			wantErr:     true,
			errContains: "template syntax error",
		},
		{
			name: "negative font size",
			tplJSON: `{
				"width_mm": 58,
				"height_mm": 40,
				"elements": [
					{"type": "text", "x": 2, "y": 2, "w": 20, "h": 5, "font_size": -1, "value": "Тест"}
				]
			}`,
			wantErr:     true,
			errContains: "font size cannot be negative",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateTemplate([]byte(tc.tplJSON))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("expected error to contain %q, got: %v", tc.errContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestRenderLabelPDF_SuccessAndVisualSave(t *testing.T) {
	tplJSON := []byte(`{
		"name": "Этикетка 58x40 EAN-13 + QR",
		"width_mm": 58.0,
		"height_mm": 40.0,
		"elements": [
			{
				"type": "rect",
				"x": 1, "y": 1, "w": 56, "h": 38
			},
			{
				"type": "text",
				"x": 2.5, "y": 2.5, "w": 53, "h": 8,
				"font_size": 7.5,
				"value": "{{.Title}}"
			},
			{
				"type": "text",
				"x": 2.5, "y": 11, "w": 36, "h": 4,
				"font_size": 6.5,
				"value": "Арт: {{.Article}}"
			},
			{
				"type": "ean_13",
				"x": 2, "y": 17, "w": 36, "h": 19,
				"value": "{{.EAN13}}"
			},
			{
				"type": "qr",
				"x": 40, "y": 17, "w": 16, "h": 16,
				"ecc": "M",
				"value": "{{.QR}}"
			}
		]
	}`)

	items := []map[string]any{
		{
			"Title":   "Футболка хлопковая базовая (чёрная, L)",
			"Article": "TS-001-BLK",
			"EAN13":   "460700123456", // 12 цифр -> контрольная цифра вычислится автоматически
			"QR":      "https://wms.local",
		},
		{
			"Title":   "Кроссовки беговые AirRun (42 размер)",
			"Article": "SN-402-WHT",
			"EAN13":   "4607001234579", // полные 13 цифр с корректной контрольной суммой
			"QR":      "https://wms.local",
		},
	}

	pdfBytes, err := RenderLabelPDF(tplJSON, items)
	if err != nil {
		t.Fatalf("failed to render PDF: %v", err)
	}

	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("result is not a valid PDF file")
	}

	// Сохраняем файл во временную директорию для ручной визуальной проверки в браузере или SumatraPDF
	outPath := filepath.Join(os.TempDir(), "test_label_58x40.pdf")
	if err := os.WriteFile(outPath, pdfBytes, 0644); err != nil {
		t.Fatalf("failed to save test PDF: %v", err)
	}
	t.Logf("Test PDF generated successfully (%d bytes): %s", len(pdfBytes), outPath)
}

func TestRenderLabelPDF_EAN8AndErrors(t *testing.T) {
	tplEAN8 := []byte(`{
		"width_mm": 58,
		"height_mm": 40,
		"elements": [
			{"type": "ean_8", "x": 10, "y": 10, "w": 38, "h": 20, "value": "{{.Code}}"}
		]
	}`)

	// Валидный EAN-8 (7 цифр без контрольной)
	pdfBytes, err := RenderLabelPDF(tplEAN8, []map[string]any{{"Code": "9638507"}})
	if err != nil {
		t.Fatalf("failed to render EAN-8: %v", err)
	}
	if len(pdfBytes) == 0 {
		t.Fatal("got empty PDF for EAN-8")
	}

	// Некорректная длина EAN-8
	_, err = RenderLabelPDF(tplEAN8, []map[string]any{{"Code": "12345"}})
	if err == nil {
		t.Fatal("expected error for invalid EAN-8 length")
	}
}
