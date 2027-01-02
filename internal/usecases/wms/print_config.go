package wms

import (
	"context"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
)

type printPrinterCatalog struct {
	repo PrintRepository
}

func (c printPrinterCatalog) ListPrinters(ctx context.Context) ([]printcfg.Printer, error) {
	printers, err := c.repo.ListPrinters(ctx)
	if err != nil {
		return nil, fmt.Errorf("list printers: %w", err)
	}
	res := make([]printcfg.Printer, 0, len(printers))
	for _, printer := range printers {
		res = append(res, printcfg.Printer{
			ID:     printer.Id,
			Name:   printer.Name,
			Online: printer.IsOnline,
			Capabilities: printcfg.Capabilities{
				Kinds: []printcfg.PrinterKind{printcfg.PrinterKind(printer.Type)},
			},
		})
	}
	return res, nil
}

// NewPrintSetupService создаёт сервис настроек и подбора параметров печати поверх
// workconfig (пользовательский слой и база) и существующего репозитория принтеров.
func NewPrintSetupService(
	settings printcfg.Settings,
	base printcfg.BaseSettings,
	templates printcfg.TemplateCatalog,
	printRepo PrintRepository,
) *printcfg.Service {
	return printcfg.NewService(settings, base, templates, printPrinterCatalog{repo: printRepo})
}
