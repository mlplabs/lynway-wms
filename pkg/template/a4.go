package template

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"text/template"

	"codeberg.org/go-pdf/fpdf"
	"codeberg.org/go-pdf/fpdf/contrib/barcode"
)

const (
	A4WidthMM  = 210.0
	A4HeightMM = 297.0
)

// A4Template описывает шаблон документа формата A4
type A4Template struct {
	Name        string      `json:"name"`
	Orientation string      `json:"orientation"` // "P" (книжная, по умолчанию) или "L" (альбомная)
	Elements    []A4Element `json:"elements"`
}

// TableColumn описывает колонку таблицы в документе A4
type TableColumn struct {
	Header string  `json:"header"` // заголовок колонки
	Width  float64 `json:"width"`  // ширина колонки в мм
	Align  string  `json:"align"`  // "L", "C", "R"
	Value  string  `json:"value"`  // Go-шаблон ячейки, например "{{.Article}}"
}

// A4Element описывает элемент на странице A4 (текст, штрихкоды, рамку, линию или таблицу)
type A4Element struct {
	Type      string        `json:"type"`       // "text", "barcode_128", "ean_13", "ean_8", "ean", "datamatrix", "qr", "rect", "line", "table"
	X         float64       `json:"x"`          // отступ слева в мм
	Y         float64       `json:"y"`          // отступ сверху в мм
	W         float64       `json:"w"`          // ширина блока в мм
	H         float64       `json:"h"`          // высота блока в мм
	FontSize  float64       `json:"font_size"`  // размер шрифта в pt
	Bold      bool          `json:"bold"`       // жирный шрифт
	Align     string        `json:"align"`      // "L", "C", "R"
	ECC       string        `json:"ecc"`        // уровень коррекции QR: "L", "M", "Q", "H"
	ShowText  *bool         `json:"show_text"`  // подпись цифр под EAN (по умолчанию true)
	Value     string        `json:"value"`      // текст или Go-шаблон
	ItemsKey  string        `json:"items_key"`  // ключ массива строк в data (для "table")
	RowHeight float64       `json:"row_height"` // высота строки таблицы в мм (по умолчанию 6.5)
	Columns   []TableColumn `json:"columns"`    // колонки (для "table")
}

// ValidateA4Template проверяет корректность JSON-шаблона документа A4.
func ValidateA4Template(tplJSON []byte) (*A4Template, error) {
	var tpl A4Template
	if err := json.Unmarshal(tplJSON, &tpl); err != nil {
		return nil, fmt.Errorf("failed to parse A4 template: %w", err)
	}

	pageW, pageH := a4PageSize(tpl.Orientation)
	if tpl.Orientation != "" && tpl.Orientation != "P" && tpl.Orientation != "L" {
		return nil, fmt.Errorf("invalid orientation '%s' (expected P or L)", tpl.Orientation)
	}
	if len(tpl.Elements) == 0 {
		return nil, errors.New("A4 template contains no elements")
	}

	var errs []string
	const eps = 0.05

	for i, el := range tpl.Elements {
		prefix := fmt.Sprintf("element #%d (%s)", i+1, el.Type)

		switch el.Type {
		case "text", "barcode_128", "ean_13", "ean_8", "ean", "datamatrix", "qr", "rect", "line", "table":
		default:
			errs = append(errs, fmt.Sprintf("%s: unknown element type", prefix))
		}

		if el.X < 0 || el.Y < 0 {
			errs = append(errs, fmt.Sprintf("%s: negative coordinates (x=%.2f, y=%.2f)", prefix, el.X, el.Y))
		}
		if el.FontSize < 0 {
			errs = append(errs, fmt.Sprintf("%s: font size cannot be negative", prefix))
		}
		if el.RowHeight < 0 {
			errs = append(errs, fmt.Sprintf("%s: row height cannot be negative", prefix))
		}
		if el.Type == "line" {
			if el.W < 0 || el.H < 0 {
				errs = append(errs, fmt.Sprintf("%s: line offsets cannot be negative (w=%.2f, h=%.2f)", prefix, el.W, el.H))
			}
			if el.X+el.W < -eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond left A4 edge (%.2f + %.2f < 0 mm)", prefix, el.X, el.W))
			}
			if el.X+el.W > pageW+eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond right A4 edge (%.2f + %.2f > %.2f mm)", prefix, el.X, el.W, pageW))
			}
			if el.Y+el.H < -eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond top A4 edge (%.2f + %.2f < 0 mm)", prefix, el.Y, el.H))
			}
			if el.Y+el.H > pageH+eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond bottom A4 edge (%.2f + %.2f > %.2f mm)", prefix, el.Y, el.H, pageH))
			}
		} else {
			if el.W <= 0 || el.H <= 0 {
				errs = append(errs, fmt.Sprintf("%s: width and height must be > 0", prefix))
			}
			if el.X+el.W > pageW+eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond right A4 edge (%.2f + %.2f > %.2f mm)", prefix, el.X, el.W, pageW))
			}
			if el.Y+el.H > pageH+eps {
				errs = append(errs, fmt.Sprintf("%s: extends beyond bottom A4 edge (%.2f + %.2f > %.2f mm)", prefix, el.Y, el.H, pageH))
			}
		}
		if el.Type == "text" && el.Align != "" && el.Align != "L" && el.Align != "C" && el.Align != "R" {
			errs = append(errs, fmt.Sprintf("%s: invalid alignment '%s' (expected L, C, or R)", prefix, el.Align))
		}
		if el.Type == "qr" && el.ECC != "" && el.ECC != "L" && el.ECC != "M" && el.ECC != "Q" && el.ECC != "H" {
			errs = append(errs, fmt.Sprintf("%s: invalid ECC level '%s' (expected L, M, Q, or H)", prefix, el.ECC))
		}

		if el.Type == "table" {
			if strings.TrimSpace(el.ItemsKey) == "" {
				errs = append(errs, fmt.Sprintf("%s: items_key is not specified for table", prefix))
			}
			if len(el.Columns) == 0 {
				errs = append(errs, fmt.Sprintf("%s: table contains no columns", prefix))
			}
			var totalColW float64
			for ci, col := range el.Columns {
				if col.Width <= 0 {
					errs = append(errs, fmt.Sprintf("%s, column #%d: width must be > 0", prefix, ci+1))
				}
				if col.Align != "" && col.Align != "L" && col.Align != "C" && col.Align != "R" {
					errs = append(errs, fmt.Sprintf("%s, column #%d: invalid alignment '%s' (expected L, C, or R)", prefix, ci+1, col.Align))
				}
				totalColW += col.Width
				if _, err := template.New("col").Parse(col.Value); err != nil {
					errs = append(errs, fmt.Sprintf("%s, column #%d: template '%s' error: %v", prefix, ci+1, col.Value, err))
				}
			}
			if totalColW > el.W+eps {
				errs = append(errs, fmt.Sprintf("%s: sum of column widths (%.2f mm) exceeds table width (%.2f mm)", prefix, totalColW, el.W))
			}
		} else if el.Type != "rect" && el.Type != "line" {
			if strings.TrimSpace(el.Value) == "" {
				errs = append(errs, fmt.Sprintf("%s: value field is empty", prefix))
			}
			if _, err := template.New("check").Parse(el.Value); err != nil {
				errs = append(errs, fmt.Sprintf("%s: template syntax error in '%s': %v", prefix, el.Value, err))
			}
		}
	}

	if len(errs) > 0 {
		return nil, errors.New("A4 template validation errors:\n - " + strings.Join(errs, "\n - "))
	}
	return &tpl, nil
}

// RenderA4DocumentPDF генерирует PDF формата A4 по шаблону и данным документа.
// Если таблица не помещается по высоте в блок H, она автоматически переносится на следующую страницу A4 с повтором шапки.
func RenderA4DocumentPDF(tplJSON []byte, data map[string]any) ([]byte, error) {
	tpl, err := ValidateA4Template(tplJSON)
	if err != nil {
		return nil, err
	}

	regular, bold, err := loadFonts()
	if err != nil {
		return nil, err
	}

	orient := tpl.Orientation
	if orient == "" {
		orient = "P"
	}

	pdf := fpdf.New(orient, "mm", "A4", "")
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)

	pdf.AddUTF8FontFromBytes("MainFont", "", regular)
	pdf.AddUTF8FontFromBytes("MainFont", "B", bold)
	pdf.SetFont("MainFont", "", 10)

	pdf.AddPage()

	_, pageH := a4PageSize(orient)
	const tablePageMargin = 15.0

	// Статические элементы всегда размещаем на первой странице.
	// Таблицы рендерим отдельно, так как они могут добавлять страницы продолжения.
	for _, el := range tpl.Elements {
		if el.Type == "table" {
			continue
		}

		renderedVal, err := applyTemplate(el.Value, data)
		if err != nil {
			return nil, fmt.Errorf("template substitution error '%s': %w", el.Value, err)
		}

		switch el.Type {
		case "text":
			fontSize := el.FontSize
			if fontSize <= 0 {
				fontSize = 10
			}
			align := el.Align
			if align == "" {
				align = "L"
			}
			style := ""
			if el.Bold {
				style = "B"
			}
			pdf.SetFont("MainFont", style, fontSize)
			pdf.SetXY(el.X, el.Y)
			lineHeight := fontSize * 0.42
			pdf.MultiCell(el.W, lineHeight, renderedVal, "", align, false)

		case "barcode_128":
			if renderedVal != "" {
				key := barcode.RegisterCode128(pdf, renderedVal)
				barcode.Barcode(pdf, key, el.X, el.Y, el.W, el.H, false)
			}

		case "ean_13", "ean_8", "ean":
			if renderedVal != "" {
				showText := el.ShowText == nil || *el.ShowText
				if err := drawVectorEAN(pdf, el.Type, renderedVal, el.X, el.Y, el.W, el.H, showText); err != nil {
					return nil, fmt.Errorf("failed to generate %s ('%s'): %w", el.Type, renderedVal, err)
				}
			}

		case "datamatrix":
			if renderedVal != "" {
				key := barcode.RegisterDataMatrix(pdf, renderedVal)
				barcode.Barcode(pdf, key, el.X, el.Y, el.W, el.H, false)
			}

		case "qr":
			if renderedVal != "" {
				if err := drawVectorQR(pdf, renderedVal, el.X, el.Y, el.W, el.H, el.ECC); err != nil {
					return nil, fmt.Errorf("failed to generate QR: %w", err)
				}
			}

		case "rect":
			pdf.SetLineWidth(0.2)
			pdf.Rect(el.X, el.Y, el.W, el.H, "D")

		case "line":
			pdf.SetLineWidth(0.2)
			pdf.Line(el.X, el.Y, el.X+el.W, el.Y+el.H)
		}
	}

	for _, el := range tpl.Elements {
		if el.Type != "table" {
			continue
		}
		if err := renderA4Table(pdf, el, data, pageH, tablePageMargin); err != nil {
			return nil, err
		}
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, fmt.Errorf("failed to build A4 PDF: %w", err)
	}
	return out.Bytes(), nil
}

func renderA4Table(pdf *fpdf.Fpdf, el A4Element, data map[string]any, pageH, pageMargin float64) error {
	fontSize := el.FontSize
	if fontSize <= 0 {
		fontSize = 9
	}
	rowH := el.RowHeight
	if rowH <= 0 {
		rowH = 6.5
	}

	drawHeader := func(startY float64) float64 {
		pdf.SetFont("MainFont", "B", fontSize)
		pdf.SetFillColor(235, 235, 235)
		pdf.SetDrawColor(0, 0, 0)
		pdf.SetLineWidth(0.2)

		curX := el.X
		for _, col := range el.Columns {
			align := col.Align
			if align == "" {
				align = "L"
			}
			pdf.SetXY(curX, startY)
			pdf.CellFormat(col.Width, rowH, col.Header, "1", 0, align, true, 0, "")
			curX += col.Width
		}
		return startY + rowH
	}

	curY := drawHeader(el.Y)
	maxY := el.Y + el.H

	rows, err := extractRows(data[el.ItemsKey])
	if err != nil {
		return fmt.Errorf("failed to read table data '%s': %w", el.ItemsKey, err)
	}

	for _, rowData := range rows {
		if curY+rowH > maxY {
			pdf.AddPage()
			curY = drawHeader(pageMargin)
			maxY = pageH - pageMargin
		}

		pdf.SetFont("MainFont", "", fontSize)
		curX := el.X
		for _, col := range el.Columns {
			val, err := applyTemplate(col.Value, rowData)
			if err != nil {
				return fmt.Errorf("cell '%s' error: %w", col.Value, err)
			}
			align := col.Align
			if align == "" {
				align = "L"
			}
			pdf.SetXY(curX, curY)
			pdf.CellFormat(col.Width, rowH, val, "1", 0, align, false, 0, "")
			curX += col.Width
		}
		curY += rowH
	}

	return nil
}

func extractRows(raw any) ([]map[string]any, error) {
	if raw == nil {
		return nil, nil
	}
	if typed, ok := raw.([]map[string]any); ok {
		return typed, nil
	}
	if sliceAny, ok := raw.([]any); ok {
		res := make([]map[string]any, 0, len(sliceAny))
		for i, item := range sliceAny {
			m, ok := item.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("row #%d is not an object", i+1)
			}
			res = append(res, m)
		}
		return res, nil
	}
	if reflect.TypeOf(raw).Kind() == reflect.Slice {
		return nil, fmt.Errorf("unsupported row slice type: %T", raw)
	}
	return nil, fmt.Errorf("field must be an array of objects, got %T", raw)
}

func a4PageSize(orientation string) (float64, float64) {
	if orientation == "L" {
		return A4HeightMM, A4WidthMM
	}
	return A4WidthMM, A4HeightMM
}
