package template

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestValidateA4Template(t *testing.T) {
	tests := []struct {
		name        string
		tplJSON     string
		wantErr     bool
		errContains string
	}{
		{
			name: "valid A4 template with table and QR",
			tplJSON: `{
				"name": "Упаковочный лист",
				"orientation": "P",
				"elements": [
					{"type": "text", "x": 15, "y": 15, "w": 120, "h": 10, "font_size": 14, "bold": true, "value": "Заказ №{{.Order}}"},
					{"type": "qr", "x": 165, "y": 12, "w": 30, "h": 30, "value": "{{.QR}}"},
					{"type": "line", "x": 15, "y": 45, "w": 180, "h": 0},
					{
						"type": "table",
						"x": 15, "y": 50, "w": 180, "h": 220,
						"items_key": "Items",
						"columns": [
							{"header": "Артикул", "width": 50, "value": "{{.Article}}"},
							{"header": "Товар", "width": 100, "value": "{{.Title}}"},
							{"header": "Кол-во", "width": 30, "align": "R", "value": "{{.Qty}}"}
						]
					}
				]
			}`,
			wantErr: false,
		},
		{
			name: "invalid orientation",
			tplJSON: `{
				"orientation": "X",
				"elements": [{"type": "line", "x": 10, "y": 10, "w": 50, "h": 0}]
			}`,
			wantErr:     true,
			errContains: "invalid orientation",
		},
		{
			name: "column widths exceed table width",
			tplJSON: `{
				"elements": [
					{
						"type": "table",
						"x": 15, "y": 20, "w": 100, "h": 100,
						"items_key": "Items",
						"columns": [
							{"header": "Колонка 1", "width": 60, "value": "{{.A}}"},
							{"header": "Колонка 2", "width": 50, "value": "{{.B}}"}
						]
					}
				]
			}`,
			wantErr:     true,
			errContains: "sum of column widths",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateA4Template([]byte(tc.tplJSON))
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected validation error, got nil")
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("expected error to contain %q, got: %v", tc.errContains, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected validation error: %v", err)
			}
		})
	}
}

func TestRenderA4DocumentPDF_MultiPageTable(t *testing.T) {
	tplJSON := []byte(`{
		"name": "Упаковочный лист A4",
		"orientation": "P",
		"elements": [
			{
				"type": "text",
				"x": 15, "y": 15, "w": 135, "h": 10,
				"font_size": 16,
				"bold": true,
				"value": "УПАКОВОЧНЫЙ ЛИСТ № {{.OrderNumber}}"
			},
			{
				"type": "text",
				"x": 15, "y": 27, "w": 135, "h": 12,
				"font_size": 10,
				"value": "Получатель: {{.Customer}}\nДата отгрузки: {{.Date}}"
			},
			{
				"type": "qr",
				"x": 165, "y": 12, "w": 30, "h": 30,
				"ecc": "M",
				"value": "{{.OrderQR}}"
			},
			{
				"type": "line",
				"x": 15, "y": 46, "w": 180, "h": 0
			},
			{
				"type": "table",
				"x": 15, "y": 52, "w": 180, "h": 215,
				"font_size": 9,
				"row_height": 7,
				"items_key": "Items",
				"columns": [
					{"header": "№", "width": 15, "align": "C", "value": "{{.Num}}"},
					{"header": "Артикул", "width": 40, "align": "L", "value": "{{.Article}}"},
					{"header": "Наименование товара", "width": 95, "align": "L", "value": "{{.Title}}"},
					{"header": "Кол-во", "width": 30, "align": "R", "value": "{{.Qty}} шт."}
				]
			}
		]
	}`)

	// Генерируем 45 строк, чтобы таблица перешла на 2-ю страницу A4
	items := make([]map[string]any, 0, 45)
	for i := 1; i <= 45; i++ {
		items = append(items, map[string]any{
			"Num":     i,
			"Article": fmt.Sprintf("ART-%04d", i),
			"Title":   fmt.Sprintf("Товарная позиция со склада №%d (стандартная упаковка)", i),
			"Qty":     (i % 5) + 1,
		})
	}

	docData := map[string]any{
		"OrderNumber": "WMS-2026-0894",
		"Customer":    "ООО «Альфа Логистик»",
		"Date":        "29.12.2026",
		"OrderQR":     "https://wms.local",
		"Items":       items,
	}

	pdfBytes, err := RenderA4DocumentPDF(tplJSON, docData)
	if err != nil {
		t.Fatalf("failed to generate A4 PDF: %v", err)
	}

	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("result is not a valid PDF document")
	}

	// Проверяем, что в PDF создано больше одной страницы
	pageCount := bytes.Count(pdfBytes, []byte("/Type /Page\n"))
	if pageCount < 2 {
		t.Fatalf("expected at least 2 pages due to table pagination, got: %d", pageCount)
	}

	outPath := filepath.Join(os.TempDir(), "test_packing_list_a4.pdf")
	if err := os.WriteFile(outPath, pdfBytes, 0644); err != nil {
		t.Fatalf("failed to save test A4 PDF: %v", err)
	}
	t.Logf("Multi-page A4 PDF (%d pages, %d bytes) saved: %s", pageCount, len(pdfBytes), outPath)
}

func TestValidateA4Template_InvalidLayoutParameters(t *testing.T) {
	tests := []struct {
		name        string
		tplJSON     string
		errContains string
	}{
		{
			name: "invalid text alignment",
			tplJSON: `{
				"elements": [
					{"type": "text", "x": 15, "y": 15, "w": 100, "h": 10, "align": "X", "value": "Текст"}
				]
			}`,
			errContains: "invalid alignment",
		},
		{
			name: "invalid QR ECC level",
			tplJSON: `{
				"elements": [
					{"type": "qr", "x": 15, "y": 15, "w": 30, "h": 30, "ecc": "X", "value": "https://example.com"}
				]
			}`,
			errContains: "invalid ECC level",
		},
		{
			name: "negative font size",
			tplJSON: `{
				"elements": [
					{"type": "text", "x": 15, "y": 15, "w": 100, "h": 10, "font_size": -1, "value": "Текст"}
				]
			}`,
			errContains: "font size cannot be negative",
		},
		{
			name: "negative row height",
			tplJSON: `{
				"elements": [
					{
						"type": "table", "x": 15, "y": 15, "w": 100, "h": 100,
						"row_height": -1, "items_key": "Items",
						"columns": [{"header": "A", "width": 100, "value": "{{.A}}"}]
					}
				]
			}`,
			errContains: "row height cannot be negative",
		},
		{
			name: "invalid column alignment",
			tplJSON: `{
				"elements": [
					{
						"type": "table", "x": 15, "y": 15, "w": 100, "h": 100,
						"items_key": "Items",
						"columns": [{"header": "A", "width": 100, "align": "X", "value": "{{.A}}"}]
					}
				]
			}`,
			errContains: "invalid alignment",
		},
		{
			name: "line with negative offset",
			tplJSON: `{
				"elements": [
					{"type": "line", "x": 50, "y": 50, "w": -20, "h": 0}
				]
			}`,
			errContains: "line offsets cannot be negative",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ValidateA4Template([]byte(tc.tplJSON))
			if err == nil {
				t.Fatal("expected validation error, got nil")
			}
			if !strings.Contains(err.Error(), tc.errContains) {
				t.Fatalf("expected error to contain %q, got: %v", tc.errContains, err)
			}
		})
	}
}

func TestRenderA4DocumentPDF_LandscapeTablePagination(t *testing.T) {
	tplJSON := []byte(`{
		"orientation": "L",
		"elements": [
			{
				"type": "table",
				"x": 15, "y": 25, "w": 267, "h": 170,
				"font_size": 9,
				"row_height": 7,
				"items_key": "Items",
				"columns": [
					{"header": "№", "width": 30, "value": "{{.Num}}"},
					{"header": "Товар", "width": 237, "value": "{{.Title}}"}
				]
			}
		]
	}`)

	items := make([]map[string]any, 0, 60)
	for i := 1; i <= 60; i++ {
		items = append(items, map[string]any{
			"Num":   i,
			"Title": fmt.Sprintf("Товар №%d", i),
		})
	}

	pdfBytes, err := RenderA4DocumentPDF(tplJSON, map[string]any{"Items": items})
	if err != nil {
		t.Fatalf("failed to generate landscape A4 PDF: %v", err)
	}

	pageCount := bytes.Count(pdfBytes, []byte("/Type /Page\n"))
	if pageCount < 3 {
		t.Fatalf("expected at least 3 pages considering landscape page height, got: %d", pageCount)
	}
}

func TestRenderA4DocumentPDF_ElementsAfterTableStayOnFirstPage(t *testing.T) {
	tplJSON := []byte(`{
		"orientation": "P",
		"elements": [
			{
				"type": "table",
				"x": 15, "y": 52, "w": 180, "h": 215,
				"font_size": 9,
				"row_height": 7,
				"items_key": "Items",
				"columns": [
					{"header": "№", "width": 30, "value": "{{.Num}}"},
					{"header": "Товар", "width": 150, "value": "{{.Title}}"}
				]
			},
			{"type": "line", "x": 20, "y": 280, "w": 170, "h": 0}
		]
	}`)

	items := make([]map[string]any, 0, 45)
	for i := 1; i <= 45; i++ {
		items = append(items, map[string]any{
			"Num":   i,
			"Title": fmt.Sprintf("Товар №%d", i),
		})
	}

	pdfBytes, err := RenderA4DocumentPDF(tplJSON, map[string]any{"Items": items})
	if err != nil {
		t.Fatalf("failed to generate A4 PDF: %v", err)
	}

	streams := decodedPageContentStreams(t, pdfBytes)
	if len(streams) < 2 {
		t.Fatalf("expected at least 2 pages, got: %d", len(streams))
	}
	if !strings.Contains(streams[0], " l S\n") {
		t.Fatal("line after table must be on the first page")
	}
	for i := 1; i < len(streams); i++ {
		if strings.Contains(streams[i], " l S\n") {
			t.Fatalf("line after table unexpectedly appeared on page %d", i+1)
		}
	}
}

var pdfStreamPattern = regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)

func decodedPageContentStreams(t *testing.T, pdfBytes []byte) []string {
	t.Helper()

	matches := pdfStreamPattern.FindAllSubmatch(pdfBytes, -1)
	var streams []string
	for _, match := range matches {
		zr, err := zlib.NewReader(bytes.NewReader(match[1]))
		if err != nil {
			continue
		}
		data, err := io.ReadAll(zr)
		_ = zr.Close()
		if err != nil {
			continue
		}
		if bytes.HasPrefix(data, []byte("0 J\n0 j\n")) {
			streams = append(streams, string(data))
		}
	}
	return streams
}
