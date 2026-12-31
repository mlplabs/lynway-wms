package template

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
)

// RenderLabelPreviewSVG генерирует схематичный SVG-макет этикетки по JSON-шаблону.
// scalePxPerMM задаёт масштаб отображения (например, 6.0 для этикетки 58x40 мм даст картинку 348x240 px).
func RenderLabelPreviewSVG(tplJSON []byte, scalePxPerMM float64) (string, error) {
	tpl, err := ValidateTemplate(tplJSON)
	if err != nil {
		return "", err
	}
	if scalePxPerMM <= 0 {
		scalePxPerMM = 6.0
	}

	var buf bytes.Buffer
	writeSVGHeader(&buf, tpl.WidthMM, tpl.HeightMM, scalePxPerMM)

	clipSeq := 0
	for _, el := range tpl.Elements {
		writeElementSVG(&buf, &clipSeq, el.Type, el.X, el.Y, el.W, el.H, el.Value, nil)
	}

	buf.WriteString("</svg>\n")
	return buf.String(), nil
}

// RenderA4PreviewSVG генерирует схематичный SVG-макет документа A4 по JSON-шаблону.
// Для A4 удобно передавать scalePxPerMM = 2.5 (получится ~525x742 px).
func RenderA4PreviewSVG(tplJSON []byte, scalePxPerMM float64) (string, error) {
	tpl, err := ValidateA4Template(tplJSON)
	if err != nil {
		return "", err
	}
	if scalePxPerMM <= 0 {
		scalePxPerMM = 2.5
	}

	pageW, pageH := a4PageSize(tpl.Orientation)

	var buf bytes.Buffer
	writeSVGHeader(&buf, pageW, pageH, scalePxPerMM)

	clipSeq := 0
	for _, el := range tpl.Elements {
		writeElementSVG(&buf, &clipSeq, el.Type, el.X, el.Y, el.W, el.H, el.Value, el.Columns)
	}

	buf.WriteString("</svg>\n")
	return buf.String(), nil
}

// RenderAnyTemplatePreviewSVG автоматически определяет тип шаблона (этикетка или A4) и строит SVG.
func RenderAnyTemplatePreviewSVG(tplJSON []byte) (string, error) {
	var probe struct {
		WidthMM float64 `json:"width_mm"`
	}
	if err := json.Unmarshal(tplJSON, &probe); err != nil {
		return "", fmt.Errorf("failed to read JSON: %w", err)
	}
	if probe.WidthMM > 0 {
		return RenderLabelPreviewSVG(tplJSON, 6.0)
	}
	return RenderA4PreviewSVG(tplJSON, 2.5)
}

func writeSVGHeader(buf *bytes.Buffer, widthMM, heightMM, scale float64) {
	pxW := widthMM * scale
	pxH := heightMM * scale

	fmt.Fprintf(buf, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.2f %.2f" style="background:#ffffff;border:1px solid #94a3b8;font-family:sans-serif;">`+"\n",
		pxW, pxH, widthMM, heightMM)

	// Сетка с шагом 10 мм для визуального контроля отступов
	buf.WriteString(`  <defs>
    <pattern id="grid10" width="10" height="10" patternUnits="userSpaceOnUse">
      <path d="M 10 0 L 0 0 0 10" fill="none" stroke="#f1f5f9" stroke-width="0.25"/>
    </pattern>
  </defs>
  <rect width="100%" height="100%" fill="url(#grid10)"/>` + "\n")

	// Подпись габаритов макета в правом нижнем углу
	fmt.Fprintf(buf, `  <text x="%.2f" y="%.2f" font-size="2.2" fill="#94a3b8" text-anchor="end">%.0f×%.0f мм</text>`+"\n",
		widthMM-1.5, heightMM-1.5, widthMM, heightMM)
}

// writeClippedText рисует текст, строго обрезанный по границам прямоугольника (x, y, w, h)
func writeClippedText(buf *bytes.Buffer, clipSeq *int, x, y, w, h, textX, textY, fontSize float64, color, weight, content string) {
	*clipSeq++
	clipID := fmt.Sprintf("clip-%d", *clipSeq)

	fmt.Fprintf(buf, `  <clipPath id="%s"><rect x="%.2f" y="%.2f" width="%.2f" height="%.2f"/></clipPath>`+"\n",
		clipID, x, y, w, h)

	weightAttr := ""
	if weight != "" {
		weightAttr = fmt.Sprintf(` font-weight="%s"`, weight)
	}
	fmt.Fprintf(buf, `  <text x="%.2f" y="%.2f" font-size="%.2f"%s fill="%s" clip-path="url(#%s)">%s</text>`+"\n",
		textX, textY, fontSize, weightAttr, color, clipID, html.EscapeString(content))
}

func writeElementSVG(buf *bytes.Buffer, clipSeq *int, elType string, x, y, w, h float64, value string, cols []TableColumn) {
	switch elType {
	case "rect":
		fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="none" stroke="#334155" stroke-width="0.25"/>`+"\n",
			x, y, w, h)

	case "line":
		fmt.Fprintf(buf, `  <line x1="%.2f" y1="%.2f" x2="%.2f" y2="%.2f" stroke="#334155" stroke-width="0.3"/>`+"\n",
			x, y, x+w, y+h)

	case "table":
		// Внешний контур всей отведённой области таблицы
		fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#f8fafc" stroke="#0284c7" stroke-width="0.3" stroke-dasharray="1,0.8"/>`+"\n",
			x, y, w, h)

		headerH := 6.5
		if headerH > h {
			headerH = h
		}
		curX := x
		for _, col := range cols {
			fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#e2e8f0" stroke="#475569" stroke-width="0.2"/>`+"\n",
				curX, y, col.Width, headerH)
			writeClippedText(buf, clipSeq, curX, y, col.Width, headerH, curX+1.0, y+headerH*0.68, 2.5, "#1e293b", "bold", col.Header)

			if y+headerH*2 <= y+h {
				fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="#ffffff" stroke="#cbd5e1" stroke-width="0.2"/>`+"\n",
					curX, y+headerH, col.Width, headerH)
				writeClippedText(buf, clipSeq, curX, y+headerH, col.Width, headerH, curX+1.0, y+headerH+headerH*0.68, 2.2, "#64748b", "", col.Value)
			}
			curX += col.Width
		}

	default:
		stroke, fill, label := "#2563eb", "#eff6ff", elType
		switch elType {
		case "text":
			stroke, fill = "#2563eb", "#eff6ff"
			label = value
		case "qr", "datamatrix":
			stroke, fill = "#7c3aed", "#f5f3ff"
			label = fmt.Sprintf("[%s] %s", elType, value)
		case "ean_13", "ean_8", "ean", "barcode_128":
			stroke, fill = "#059669", "#ecfdf5"
			label = fmt.Sprintf("[%s] %s", elType, value)
		}

		fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="%s" stroke="%s" stroke-width="0.25" stroke-dasharray="0.8,0.6"/>`+"\n",
			x, y, w, h, fill, stroke)

		if elType == "qr" || elType == "datamatrix" {
			side := w
			if h < side {
				side = h
			}
			fmt.Fprintf(buf, `  <rect x="%.2f" y="%.2f" width="%.2f" height="%.2f" fill="none" stroke="%s" stroke-width="0.2"/>`+"\n",
				x+0.8, y+0.8, side-1.6, side-1.6, stroke)
		}

		fontSize := 2.4
		if h < 4 {
			fontSize = h * 0.55
		}
		writeClippedText(buf, clipSeq, x, y, w, h, x+0.8, y+fontSize+0.6, fontSize, stroke, "", label)
	}
}
