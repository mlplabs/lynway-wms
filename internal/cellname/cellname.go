package cellname

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const (
	// DefaultTemplate — шаблон имени ячейки по умолчанию.
	DefaultTemplate = "{zone:02}-{section:1}-{passage:02}-{rack:03}-{floor:02}-{number:02}"

	maxWidth = 6
)

// Coords — координаты ячейки для подстановки в шаблон.
type Coords struct {
	Zone    int
	Section int
	Passage int
	Rack    int
	Floor   int
	Number  int
}

var (
	braceChunkRe = regexp.MustCompile(`\{[^{}]*\}`)
	tokenRe      = regexp.MustCompile(`^\{([a-z]+)(?::([0-9]+))?\}$`)
)

// Validate проверяет синтаксис шаблона имени ячейки.
func Validate(tmpl string) error {
	if tmpl == "" {
		return fmt.Errorf("cell name template is empty")
	}

	for _, r := range tmpl {
		if unicode.IsControl(r) {
			return fmt.Errorf("cell name template contains control character %q", r)
		}
	}

	chunks := braceChunkRe.FindAllString(tmpl, -1)
	rest := braceChunkRe.ReplaceAllString(tmpl, "")
	if strings.ContainsAny(rest, "{}") {
		return fmt.Errorf("cell name template has an unmatched brace")
	}
	if len(chunks) == 0 {
		return fmt.Errorf("cell name template must contain at least one field")
	}

	for _, chunk := range chunks {
		if err := validateToken(chunk); err != nil {
			return err
		}
	}

	return nil
}

// Format подставляет координаты в именованные поля шаблона.
// Литеральные символы (включая кириллицу и пробелы) сохраняются как есть.
func Format(tmpl string, c Coords) (string, error) {
	if err := Validate(tmpl); err != nil {
		return "", err
	}

	var formatErr error
	out := braceChunkRe.ReplaceAllStringFunc(tmpl, func(chunk string) string {
		m := tokenRe.FindStringSubmatch(chunk)
		if m == nil {
			formatErr = fmt.Errorf("invalid cell name token %q", chunk)
			return chunk
		}

		value, ok := fieldValue(m[1], c)
		if !ok {
			formatErr = fmt.Errorf("unknown cell name field %q", m[1])
			return chunk
		}

		width := 0
		if m[2] != "" {
			width, _ = strconv.Atoi(m[2])
		}

		s := strconv.Itoa(value)
		if width > len(s) {
			s = strings.Repeat("0", width-len(s)) + s
		}
		return s
	})
	if formatErr != nil {
		return "", formatErr
	}

	return out, nil
}

func validateToken(chunk string) error {
	m := tokenRe.FindStringSubmatch(chunk)
	if m == nil {
		return fmt.Errorf("invalid cell name token %q", chunk)
	}

	if _, ok := fieldValue(m[1], Coords{}); !ok {
		return fmt.Errorf("unknown cell name field %q", m[1])
	}

	if m[2] != "" {
		width, err := strconv.Atoi(m[2])
		if err != nil || width < 1 || width > maxWidth {
			return fmt.Errorf("invalid width in cell name token %q (allowed 1..%d)", chunk, maxWidth)
		}
	}

	return nil
}

func fieldValue(field string, c Coords) (int, bool) {
	switch field {
	case "zone":
		return c.Zone, true
	case "section":
		return c.Section, true
	case "passage":
		return c.Passage, true
	case "rack":
		return c.Rack, true
	case "floor":
		return c.Floor, true
	case "number":
		return c.Number, true
	default:
		return 0, false
	}
}
