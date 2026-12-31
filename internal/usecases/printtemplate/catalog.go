package printtemplate

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
)

// Catalog адаптирует каталог шаблонов WMS к контракту printcfg.TemplateCatalog.
type Catalog struct {
	service *Service
}

// NewCatalog создаёт адаптер каталога шаблонов для подбора параметров печати.
func NewCatalog(service *Service) *Catalog {
	return &Catalog{service: service}
}

// GetTemplate возвращает минимальные метаданные шаблона для printcfg.
func (c *Catalog) GetTemplate(ctx context.Context, id int) (*printcfg.Template, error) {
	tpl, err := c.service.Get(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("%w: %d", printcfg.ErrTemplateNotFound, id)
		}
		return nil, err
	}
	return &printcfg.Template{
		ID:        tpl.ID,
		PrintType: tpl.PrintType,
		Media:     tpl.Media,
	}, nil
}
