package template

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"text/template"

	"codeberg.org/go-pdf/fpdf"
	"codeberg.org/go-pdf/fpdf/contrib/barcode"
	"github.com/boombuler/barcode/ean"
	pdffont "github.com/mlplabs/lynway-wms/pkg/fonts"
	"rsc.io/qr"
)

var (
	fontsOnce    sync.Once
	regularBytes []byte
	boldBytes    []byte
	fontsErr     error
)

func loadFonts() ([]byte, []byte, error) {
	fontsOnce.Do(func() {
		regularBytes, fontsErr = base64.StdEncoding.DecodeString(pdffont.ArialBase64)
		if fontsErr != nil {
			fontsErr = fmt.Errorf("failed to decode regular font: %w", fontsErr)
			return
		}
		boldBytes, fontsErr = base64.StdEncoding.DecodeString(pdffont.ArialBoldBase64)
		if fontsErr != nil {
			fontsErr = fmt.Errorf("failed to decode bold font: %w", fontsErr)
		}
	})
	return regularBytes, boldBytes, fontsErr
}

// LabelTemplate описывает макет этикетки в миллиметрах
type LabelTemplate struct {
	Name     string         `json:"name"`
	WidthMM  float64        `json:"width_mm"`
	HeightMM float64        `json:"height_mm"`
	Elements []LabelElement `json:"elements"`
}

// LabelElement описывает отдельный блок на этикетке
type LabelElement struct {
	Type     string  `json:"type"`      // "text", "barcode_128", "ean_13", "ean_8", "ean", "datamatrix", "qr", "rect"
	X        float64 `json:"x"`         // отступ слева в мм
	Y        float64 `json:"y"`         // отступ сверху в мм
	W        float64 `json:"w"`         // ширина блока в мм
	H        float64 `json:"h"`         // высота блока в мм
	FontSize float64 `json:"font_size"` // кегль шрифта в pt (для text)
	Bold     bool    `json:"bold"`      // жирное начертание (для text)
	Align    string  `json:"align"`     // "L", "C", "R"
	ECC      string  `json:"ecc"`       // уровень коррекции QR: "L", "M" (по умолчанию), "Q", "H"
	ShowText *bool   `json:"show_text"` // показывать ли цифры под EAN (по умолчанию true)
	Value    string  `json:"value"`     // текст или Go-шаблон вида "{{.Article}}"
}

// ValidateTemplate проверяет JSON-шаблон на корректность размеров, координат и синтаксиса.
func ValidateTemplate(tplJSON []byte) (*LabelTemplate, error) {
	var tpl LabelTemplate
	if err := json.Unmarshal(tplJSON, &tpl); err != nil {
		return nil, fmt.Errorf("failed to parse JSON template: %w", err)
	}

	var errs []string

	if tpl.WidthMM <= 0 || tpl.HeightMM <= 0 {
		errs = append(errs, fmt.Sprintf("invalid label size: %.2f×%.2f mm", tpl.WidthMM, tpl.HeightMM))
	}
	if len(tpl.Elements) == 0 {
		errs = append(errs, "template contains no elements")
	}

	const eps = 0.05

	for i, el := range tpl.Elements {
		prefix := fmt.Sprintf("element #%d (%s)", i+1, el.Type)

		switch el.Type {
		case "text", "barcode_128", "ean_13", "ean_8", "ean", "datamatrix", "qr", "rect":
		default:
			errs = append(errs, fmt.Sprintf("%s: unknown element type", prefix))
		}

		if el.X < 0 || el.Y < 0 {
			errs = append(errs, fmt.Sprintf("%s: negative coordinates (x=%.2f, y=%.2f)", prefix, el.X, el.Y))
		}
		if el.FontSize < 0 {
			errs = append(errs, fmt.Sprintf("%s: font size cannot be negative", prefix))
		}
		if el.W <= 0 || el.H <= 0 {
			errs = append(errs, fmt.Sprintf("%s: width and height must be > 0 (w=%.2f, h=%.2f)", prefix, el.W, el.H))
		}
		if tpl.WidthMM > 0 && el.X+el.W > tpl.WidthMM+eps {
			errs = append(errs, fmt.Sprintf("%s: extends beyond right edge (%.2f + %.2f > %.2f mm)", prefix, el.X, el.W, tpl.WidthMM))
		}
		if tpl.HeightMM > 0 && el.Y+el.H > tpl.HeightMM+eps {
			errs = append(errs, fmt.Sprintf("%s: extends beyond bottom edge (%.2f + %.2f > %.2f mm)", prefix, el.Y, el.H, tpl.HeightMM))
		}

		if el.Type == "text" && el.Align != "" && el.Align != "L" && el.Align != "C" && el.Align != "R" {
			errs = append(errs, fmt.Sprintf("%s: invalid alignment '%s' (expected L, C, or R)", prefix, el.Align))
		}
		if el.Type == "qr" && el.ECC != "" && el.ECC != "L" && el.ECC != "M" && el.ECC != "Q" && el.ECC != "H" {
			errs = append(errs, fmt.Sprintf("%s: invalid ECC level '%s' (expected L, M, Q, or H)", prefix, el.ECC))
		}

		if el.Type != "rect" && strings.TrimSpace(el.Value) == "" {
			errs = append(errs, fmt.Sprintf("%s: value field is empty", prefix))
		}
		if el.Value != "" {
			if _, err := template.New("check").Parse(el.Value); err != nil {
				errs = append(errs, fmt.Sprintf("%s: template syntax error in '%s': %v", prefix, el.Value, err))
			}
		}
	}

	if len(errs) > 0 {
		return nil, errors.New("template validation errors:\n - " + strings.Join(errs, "\n - "))
	}
	return &tpl, nil
}

// RenderLabelPDF собирает PDF-документ из JSON-шаблона и карты переменных.
// При передаче среза items в одном PDF формируется многостраничная лента этикеток.
func RenderLabelPDF(tplJSON []byte, items []map[string]any) ([]byte, error) {
	tpl, err := ValidateTemplate(tplJSON)
	if err != nil {
		return nil, err
	}

	regular, bold, err := loadFonts()
	if err != nil {
		return nil, err
	}

	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: tpl.WidthMM, Ht: tpl.HeightMM},
	})
	pdf.SetMargins(0, 0, 0)
	pdf.SetAutoPageBreak(false, 0)

	pdf.AddUTF8FontFromBytes("MainFont", "", regular)
	pdf.AddUTF8FontFromBytes("MainFont", "B", bold)
	pdf.SetFont("MainFont", "", 8)

	for _, data := range items {
		pdf.AddPage()

		for _, el := range tpl.Elements {
			renderedVal, err := applyTemplate(el.Value, data)
			if err != nil {
				return nil, fmt.Errorf("template substitution error '%s': %w", el.Value, err)
			}

			switch el.Type {
			case "text":
				fontSize := el.FontSize
				if fontSize <= 0 {
					fontSize = 8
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
			}
		}
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, fmt.Errorf("failed to build PDF: %w", err)
	}
	return out.Bytes(), nil
}

func drawVectorEAN(pdf *fpdf.Fpdf, kind, code string, x, y, w, h float64, showText bool) error {
	clean := strings.TrimSpace(code)

	switch kind {
	case "ean_8":
		if len(clean) != 7 && len(clean) != 8 {
			return fmt.Errorf("EAN-8 must contain 7 or 8 digits, got %d", len(clean))
		}
	case "ean_13":
		if len(clean) != 12 && len(clean) != 13 {
			return fmt.Errorf("EAN-13 must contain 12 or 13 digits, got %d", len(clean))
		}
	}

	bcode, err := ean.Encode(clean)
	if err != nil {
		return err
	}

	fullDigits := bcode.Content()
	totalModules := bcode.Bounds().Dx()
	isEAN13 := len(fullDigits) == 13

	leftQuiet := 2.0
	rightQuiet := 2.0
	if isEAN13 && showText {
		leftQuiet = 7.0
	}

	moduleW := w / (float64(totalModules) + leftQuiet + rightQuiet)
	barsStartX := x + leftQuiet*moduleW

	shortBarH := h
	guardBarH := h
	if showText {
		guardBarH = h * 0.94
		shortBarH = h * 0.80
	}

	isGuard := func(idx int) bool {
		if isEAN13 {
			return idx < 3 || (idx >= 45 && idx <= 49) || idx >= 92
		}
		return idx < 3 || (idx >= 31 && idx <= 35) || idx >= 64
	}

	pdf.SetFillColor(0, 0, 0)
	overlap := moduleW * 0.03

	for i := 0; i < totalModules; i++ {
		r, _, _, _ := bcode.At(i, 0).RGBA()
		if r == 0 {
			bh := shortBarH
			if isGuard(i) {
				bh = guardBarH
			}
			bw := moduleW
			if i < totalModules-1 {
				bw += overlap
			}
			pdf.Rect(barsStartX+float64(i)*moduleW, y, bw, bh, "F")
		}
	}

	if !showText {
		return nil
	}

	fontSize := moduleW * 19.5
	if fontSize < 5 {
		fontSize = 5
	}
	pdf.SetFont("MainFont", "", fontSize)
	pdf.SetTextColor(0, 0, 0)

	textY := y + shortBarH + (h-shortBarH)*0.78

	drawCenteredChar := func(ch byte, centerX float64) {
		s := string(ch)
		sw := pdf.GetStringWidth(s)
		pdf.Text(centerX-sw/2, textY, s)
	}

	if isEAN13 {
		drawCenteredChar(fullDigits[0], barsStartX-3.8*moduleW)
		for i := 0; i < 6; i++ {
			cx := barsStartX + (3.0+float64(i)*7.0+3.5)*moduleW
			drawCenteredChar(fullDigits[1+i], cx)
		}
		for i := 0; i < 6; i++ {
			cx := barsStartX + (50.0+float64(i)*7.0+3.5)*moduleW
			drawCenteredChar(fullDigits[7+i], cx)
		}
	} else {
		for i := 0; i < 4; i++ {
			cx := barsStartX + (3.0+float64(i)*7.0+3.5)*moduleW
			drawCenteredChar(fullDigits[i], cx)
		}
		for i := 0; i < 4; i++ {
			cx := barsStartX + (36.0+float64(i)*7.0+3.5)*moduleW
			drawCenteredChar(fullDigits[4+i], cx)
		}
	}

	return nil
}

func drawVectorQR(pdf *fpdf.Fpdf, text string, x, y, w, h float64, ecc string) error {
	level := qr.M
	switch ecc {
	case "L":
		level = qr.L
	case "Q":
		level = qr.Q
	case "H":
		level = qr.H
	}

	code, err := qr.Encode(text, level)
	if err != nil {
		return err
	}

	side := w
	if h < side {
		side = h
	}
	offsetX := x + (w-side)/2
	offsetY := y + (h-side)/2

	const quietModules = 4
	totalModules := code.Size + quietModules*2
	moduleSize := side / float64(totalModules)

	startX := offsetX + float64(quietModules)*moduleSize
	startY := offsetY + float64(quietModules)*moduleSize

	overlap := moduleSize * 0.03

	pdf.SetFillColor(0, 0, 0)
	for row := 0; row < code.Size; row++ {
		for col := 0; col < code.Size; col++ {
			if code.Black(col, row) {
				rw := moduleSize
				rh := moduleSize
				if col < code.Size-1 {
					rw += overlap
				}
				if row < code.Size-1 {
					rh += overlap
				}
				pdf.Rect(
					startX+float64(col)*moduleSize,
					startY+float64(row)*moduleSize,
					rw,
					rh,
					"F",
				)
			}
		}
	}
	return nil
}

func applyTemplate(raw string, data map[string]any) (string, error) {
	if raw == "" {
		return "", nil
	}
	t, err := template.New("el").Parse(raw)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
