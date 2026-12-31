package printtemplate

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
)

var (
	ErrNotFound         = errors.New("print template not found")
	ErrInvalidName      = errors.New("template name is required")
	ErrInvalidPrintType = errors.New("invalid print type")
	ErrValidation       = errors.New("template validation failed")
)

// Template — текущее состояние шаблона печати без истории версий.
type Template struct {
	ID        int
	Name      string
	PrintType printcfg.PrintType
	Body      json.RawMessage
	Media     printcfg.Media
	CreatedBy *int
	UpdatedBy *int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Input — поля шаблона, которые задаёт редактор при создании или перезаписи.
type Input struct {
	Name      string
	PrintType printcfg.PrintType
	Body      json.RawMessage
}

// Preview — результат серверной проверки и схематичного предпросмотра шаблона.
type Preview struct {
	Media printcfg.Media
	SVG   string
}

// Store — контракт хранения текущих шаблонов печати.
type Store interface {
	List(ctx context.Context) ([]Template, error)
	Get(ctx context.Context, id int) (*Template, error)
	Create(ctx context.Context, tpl *Template) (*Template, error)
	Update(ctx context.Context, tpl *Template) (*Template, error)
	Delete(ctx context.Context, id int) error
}
