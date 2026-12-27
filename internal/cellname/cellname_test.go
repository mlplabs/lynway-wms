package cellname

import "testing"

func TestValidateValidTemplates(t *testing.T) {
	templates := []string{
		DefaultTemplate,
		"{rack:02}-{floor:02}-{number:02}",
		"Зона {zone:02} стеллаж {rack:03}-{number:02}",
		"{number}",
		"{number:02}/{zone:02}/{section}",
	}

	for _, tmpl := range templates {
		if err := Validate(tmpl); err != nil {
			t.Errorf("Validate(%q): unexpected error: %v", tmpl, err)
		}
	}
}

func TestValidateInvalidTemplates(t *testing.T) {
	templates := []string{
		"",
		"no tokens",
		"{unknown}",
		"{Zone}",
		"{zone:}",
		"{zone:0}",
		"{zone:7}",
		"{zone:02",
		"zone:02}",
		"{zone:02}\n{number:02}",
		"{zone:02}\t{number:02}",
	}

	for _, tmpl := range templates {
		if err := Validate(tmpl); err == nil {
			t.Errorf("Validate(%q): expected error", tmpl)
		}
	}
}

func TestFormatDefaultTemplate(t *testing.T) {
	got, err := Format(DefaultTemplate, Coords{
		Zone:    2,
		Section: 1,
		Passage: 3,
		Rack:    4,
		Floor:   5,
		Number:  6,
	})
	if err != nil {
		t.Fatalf("Format: %v", err)
	}

	if want := "02-1-03-004-05-06"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestFormatSimplifiedTemplate(t *testing.T) {
	got, err := Format("{rack:02}-{floor:02}-{number:02}", Coords{
		Zone:    2,
		Section: 1,
		Passage: 3,
		Rack:    4,
		Floor:   5,
		Number:  6,
	})
	if err != nil {
		t.Fatalf("Format: %v", err)
	}

	if want := "04-05-06"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestFormatPreservesLiterals(t *testing.T) {
	got, err := Format("Зона {zone:02} стеллаж {rack:03}-{number:02}", Coords{
		Zone:   2,
		Rack:   4,
		Number: 6,
	})
	if err != nil {
		t.Fatalf("Format: %v", err)
	}

	if want := "Зона 02 стеллаж 004-06"; got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestFormatWithoutPadding(t *testing.T) {
	got, err := Format("{number}", Coords{Number: 6})
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got != "6" {
		t.Fatalf("expected %q, got %q", "6", got)
	}
}

func TestFormatKeepsLongerValue(t *testing.T) {
	got, err := Format("{number:02}", Coords{Number: 123})
	if err != nil {
		t.Fatalf("Format: %v", err)
	}
	if got != "123" {
		t.Fatalf("expected %q, got %q", "123", got)
	}
}

func TestFormatInvalidTemplate(t *testing.T) {
	if _, err := Format("{unknown}", Coords{}); err == nil {
		t.Fatal("expected error for unknown field")
	}
}
