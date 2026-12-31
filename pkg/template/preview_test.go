package template

import (
	"strings"
	"testing"
)

func TestRenderLabelPreviewSVG_UsesSVGNamespace(t *testing.T) {
	tplJSON := []byte(`{
		"width_mm": 58,
		"height_mm": 40,
		"elements": [
			{"type": "text", "x": 2, "y": 2, "w": 54, "h": 6, "value": "{{.Title}}"}
		]
	}`)

	svg, err := RenderLabelPreviewSVG(tplJSON, 6.0)
	if err != nil {
		t.Fatalf("failed to generate SVG preview: %v", err)
	}
	if !strings.Contains(svg, `xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatalf("SVG must use the correct namespace, got: %s", svg[:min(len(svg), 200)])
	}
}

func TestRenderAnyTemplatePreviewSVG_A4Landscape(t *testing.T) {
	tplJSON := []byte(`{
		"orientation": "L",
		"elements": [
			{"type": "line", "x": 15, "y": 15, "w": 100, "h": 0}
		]
	}`)

	svg, err := RenderAnyTemplatePreviewSVG(tplJSON)
	if err != nil {
		t.Fatalf("failed to generate A4 SVG preview: %v", err)
	}
	if !strings.Contains(svg, `viewBox="0 0 297.00 210.00"`) {
		t.Fatalf("expected landscape viewBox 297x210, got: %s", svg[:min(len(svg), 250)])
	}
}
