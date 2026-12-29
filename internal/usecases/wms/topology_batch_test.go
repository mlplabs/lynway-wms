package wms

import (
	"testing"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms/cells"
)

func TestExpandCellAxesNames(t *testing.T) {
	axes := model.CellAxes{
		Section: model.AxisRange{From: 1, To: 1},
		Passage: model.AxisRange{From: 1, To: 2},
		Rack:    model.AxisRange{From: 1, To: 1},
		Floor:   model.AxisRange{From: 1, To: 1},
		Number:  model.AxisRange{From: 1, To: 2},
	}

	coords, err := expandCellAxes(2, axes, 100, cells.DefaultTemplate)
	if err != nil {
		t.Fatalf("expandCellAxes: %v", err)
	}

	want := []string{
		"02-1-01-001-01-01",
		"02-1-01-001-01-02",
		"02-1-02-001-01-01",
		"02-1-02-001-01-02",
	}
	if len(coords) != len(want) {
		t.Fatalf("expected %d coords, got %d", len(want), len(coords))
	}
	for i, w := range want {
		if coords[i].Name != w {
			t.Errorf("coord %d: expected %q, got %q", i, w, coords[i].Name)
		}
	}
}

func TestExpandCellAxesSimplifiedTemplate(t *testing.T) {
	axes := model.CellAxes{
		Section: model.AxisRange{From: 1, To: 1},
		Passage: model.AxisRange{From: 1, To: 1},
		Rack:    model.AxisRange{From: 4, To: 4},
		Floor:   model.AxisRange{From: 5, To: 5},
		Number:  model.AxisRange{From: 6, To: 6},
	}

	coords, err := expandCellAxes(2, axes, 100, "Место {rack:02}-{number:02}")
	if err != nil {
		t.Fatalf("expandCellAxes: %v", err)
	}

	if len(coords) != 1 {
		t.Fatalf("expected 1 coord, got %d", len(coords))
	}
	if want := "Место 04-06"; coords[0].Name != want {
		t.Fatalf("expected %q, got %q", want, coords[0].Name)
	}
}
