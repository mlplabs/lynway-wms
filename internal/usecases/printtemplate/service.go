package printtemplate

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	tplpkg "github.com/mlplabs/lynway-wms/pkg/template"
)

// Service управляет каталогом текущих шаблонов печати без истории версий.
type Service struct {
	store Store
}

// NewService создаёт сервис каталога шаблонов поверх хранилища.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// List возвращает все текущие шаблоны.
func (s *Service) List(ctx context.Context) ([]Template, error) {
	templates, err := s.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list print templates: %w", err)
	}
	return templates, nil
}

// Get возвращает шаблон по идентификатору.
func (s *Service) Get(ctx context.Context, id int) (*Template, error) {
	tpl, err := s.store.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("print template %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get print template %d: %w", id, err)
	}
	return tpl, nil
}

// Create проверяет шаблон и сохраняет его текущую версию.
func (s *Service) Create(ctx context.Context, input Input, createdBy *int) (*Template, error) {
	name, media, err := prepare(input)
	if err != nil {
		return nil, err
	}
	tpl := &Template{
		Name:      name,
		PrintType: input.PrintType,
		Body:      cloneBody(input.Body),
		Media:     media,
		CreatedBy: cloneIntPtr(createdBy),
		UpdatedBy: cloneIntPtr(createdBy),
	}
	created, err := s.store.Create(ctx, tpl)
	if err != nil {
		return nil, fmt.Errorf("create print template: %w", err)
	}
	return created, nil
}

// Update перезаписывает текущий шаблон без сохранения истории версий.
func (s *Service) Update(ctx context.Context, id int, input Input, updatedBy *int) (*Template, error) {
	name, media, err := prepare(input)
	if err != nil {
		return nil, err
	}
	tpl := &Template{
		ID:        id,
		Name:      name,
		PrintType: input.PrintType,
		Body:      cloneBody(input.Body),
		Media:     media,
		UpdatedBy: cloneIntPtr(updatedBy),
	}
	updated, err := s.store.Update(ctx, tpl)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("print template %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("update print template %d: %w", id, err)
	}
	return updated, nil
}

// Delete удаляет шаблон из каталога.
func (s *Service) Delete(ctx context.Context, id int) error {
	if err := s.store.Delete(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("print template %d: %w", id, ErrNotFound)
		}
		return fmt.Errorf("delete print template %d: %w", id, err)
	}
	return nil
}

// Preview проверяет JSON-шаблон и строит схематичный SVG-макет до сохранения.
func (s *Service) Preview(printType printcfg.PrintType, body json.RawMessage) (*Preview, error) {
	media, err := validate(printType, body)
	if err != nil {
		return nil, err
	}

	var svg string
	if printType == printcfg.TypeDocument {
		svg, err = tplpkg.RenderA4PreviewSVG(body, 2.5)
	} else {
		svg, err = tplpkg.RenderLabelPreviewSVG(body, 6.0)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	return &Preview{Media: media, SVG: svg}, nil
}

// prepare проверяет входные поля шаблона и вычисляет физический носитель.
func prepare(input Input) (string, printcfg.Media, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return "", printcfg.Media{}, ErrInvalidName
	}
	media, err := validate(input.PrintType, input.Body)
	if err != nil {
		return "", printcfg.Media{}, err
	}
	return name, media, nil
}

// validate проверяет тип печати и JSON-тело шаблона, возвращая параметры носителя.
func validate(printType printcfg.PrintType, body json.RawMessage) (printcfg.Media, error) {
	if !printType.Valid() {
		return printcfg.Media{}, fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return printcfg.Media{}, fmt.Errorf("%w: template body is empty", ErrValidation)
	}

	if printType == printcfg.TypeDocument {
		tpl, err := tplpkg.ValidateA4Template(body)
		if err != nil {
			return printcfg.Media{}, fmt.Errorf("%w: %v", ErrValidation, err)
		}
		width, height := tplpkg.A4WidthMM, tplpkg.A4HeightMM
		if tpl.Orientation == "L" {
			width, height = height, width
		}
		return printcfg.Media{
			Kind:     printcfg.MediaDocument,
			WidthMM:  width,
			HeightMM: height,
		}, nil
	}

	tpl, err := tplpkg.ValidateTemplate(body)
	if err != nil {
		return printcfg.Media{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}
	return printcfg.Media{
		Kind:     printcfg.MediaLabel,
		WidthMM:  tpl.WidthMM,
		HeightMM: tpl.HeightMM,
	}, nil
}

// cloneBody возвращает независимую копию JSON-тела шаблона.
func cloneBody(body json.RawMessage) json.RawMessage {
	if body == nil {
		return nil
	}
	res := make(json.RawMessage, len(body))
	copy(res, body)
	return res
}

// cloneIntPtr возвращает независимую копию необязательного идентификатора пользователя.
func cloneIntPtr(v *int) *int {
	if v == nil {
		return nil
	}
	res := *v
	return &res
}
