package printcfg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

// Settings — часть workconfig.Service, необходимая сервису печати.
type Settings interface {
	Resolve(ctx context.Context, subject workconfig.Subject) (workconfig.Snapshot, error)
	OwnValues(ctx context.Context, subject workconfig.Subject) (workconfig.Values, error)
	SetDefault(ctx context.Context, userID int, patch workconfig.Patch) error
	ResetDefault(ctx context.Context, userID int, keys ...workconfig.Key) error
}

// BaseSettings — часть workconfig.Common для чтения и изменения базового слоя.
type BaseSettings interface {
	GetBase(ctx context.Context) (workconfig.Values, error)
	SetBase(ctx context.Context, patch workconfig.Patch) error
	ResetBase(ctx context.Context, keys ...workconfig.Key) error
}

type Service struct {
	settings  Settings
	base      BaseSettings
	templates TemplateCatalog
	printers  PrinterCatalog
}

// NewService создаёт сервис печати поверх настроек базы и пользователей,
// каталога шаблонов и каталога принтеров.
func NewService(
	settings Settings,
	base BaseSettings,
	templates TemplateCatalog,
	printers PrinterCatalog,
) *Service {
	return &Service{
		settings:  settings,
		base:      base,
		templates: templates,
		printers:  printers,
	}
}

type Request struct {
	Subject workconfig.Subject
	Type    PrintType

	// Явный выбор из диалога. nil означает «использовать настройки / автоматически».
	TemplateID *int
	PrinterID  *int
}

// ResolvePrint подбирает шаблон и принтер для запроса и возвращает подобранные
// параметры печати либо статус, требующий действия пользователя.
func (p *Service) ResolvePrint(ctx context.Context, req Request) (PrintSetup, error) {
	if !req.Type.Valid() {
		return PrintSetup{}, fmt.Errorf("%w: %q", ErrInvalidPrintType, req.Type)
	}
	if p.settings == nil {
		return PrintSetup{}, errors.New("printcfg: settings service is not configured")
	}

	setup := PrintSetup{
		PrintType:      req.Type,
		PrinterOptions: []PrinterOption{},
	}

	snapshot, err := p.settings.Resolve(ctx, req.Subject)
	if err != nil {
		return PrintSetup{}, fmt.Errorf("resolve print settings: %w", err)
	}

	template, reason, err := p.resolveTemplate(ctx, req, snapshot)
	if err != nil {
		return PrintSetup{}, err
	}
	if template == nil {
		setup.Status = StatusNeedTemplate
		setup.Reason = reason
		return setup, nil
	}
	setup.TemplateID = template.ID
	setup.ExpectedMedia = expectedMedia(template, req.Type)

	if p.printers == nil {
		return PrintSetup{}, errors.New("printcfg: printer catalog is not configured")
	}
	printers, err := p.printers.ListPrinters(ctx)
	if err != nil {
		return PrintSetup{}, fmt.Errorf("list printers: %w", err)
	}

	selectedID, err := resolvePrinterSelection(req, snapshot)
	if err != nil {
		return PrintSetup{}, err
	}
	if selectedID != nil {
		printer := findPrinter(printers, *selectedID)
		if printer == nil {
			setup.Status = StatusPrinterUnavailable
			setup.Reason = fmt.Sprintf("printer %d not found", *selectedID)
			return setup, nil
		}
		return checkChosenPrinter(setup, template, *printer), nil
	}

	return resolveAutomaticPrinter(setup, template, req.Type, printers), nil
}

// resolveTemplate выбирает шаблон по явному запросу или настройке типа печати,
// не подменяя выбранный при ошибке.
func (p *Service) resolveTemplate(
	ctx context.Context,
	req Request,
	snapshot workconfig.Snapshot,
) (*Template, string, error) {
	if p.templates == nil {
		return nil, "", errors.New("printcfg: template catalog is not configured")
	}

	if req.TemplateID != nil {
		if *req.TemplateID <= 0 {
			return nil, "", fmt.Errorf("invalid template id %d", *req.TemplateID)
		}
		template, err := p.getTemplate(ctx, *req.TemplateID, req.Type)
		if err != nil {
			return nil, "", err
		}
		return template, "", nil
	}

	raw, ok := snapshot.Raw(KeyTemplateForType(req.Type))
	if ok {
		if isJSONNull(raw) {
			return nil, fmt.Sprintf("template is explicitly unset for %s", req.Type), nil
		}
		var id int
		if err := json.Unmarshal(raw, &id); err != nil {
			return nil, "", fmt.Errorf("decode template setting for %s: %w", req.Type, err)
		}
		if id <= 0 {
			return nil, "", fmt.Errorf("invalid template id %d for %s", id, req.Type)
		}
		template, err := p.getTemplate(ctx, id, req.Type)
		if err != nil {
			return nil, "", err
		}
		return template, "", nil
	}

	return nil, fmt.Sprintf("no template configured for %s", req.Type), nil
}

// getTemplate загружает шаблон по идентификатору и проверяет его соответствие типу печати.
func (p *Service) getTemplate(ctx context.Context, id int, printType PrintType) (*Template, error) {
	template, err := p.templates.GetTemplate(ctx, id)
	if err != nil {
		if errors.Is(err, ErrTemplateNotFound) {
			return nil, fmt.Errorf("%w: %d", ErrTemplateNotFound, id)
		}
		return nil, fmt.Errorf("get template %d: %w", id, err)
	}
	if template == nil {
		return nil, fmt.Errorf("%w: %d", ErrTemplateNotFound, id)
	}
	if template.ID == 0 {
		template.ID = id
	}
	if template.PrintType != "" && template.PrintType != printType {
		return nil, fmt.Errorf(
			"%w: template %d is for %s, not %s",
			ErrTemplateIncompatible, template.ID, template.PrintType, printType,
		)
	}
	return template, nil
}

// resolvePrinterSelection определяет явно выбранный или назначенный принтер; nil означает автоматический выбор.
func resolvePrinterSelection(req Request, snapshot workconfig.Snapshot) (*int, error) {
	if req.PrinterID != nil {
		if *req.PrinterID <= 0 {
			return nil, fmt.Errorf("invalid printer id %d", *req.PrinterID)
		}
		id := *req.PrinterID
		return &id, nil
	}

	if id, present, err := nullableIntSetting(snapshot, KeyPrinterForType(req.Type)); err != nil {
		return nil, err
	} else if present {
		return id, nil
	}

	if id, present, err := nullableIntSetting(snapshot, KeyPrinterForKind(req.Type.PrinterKind())); err != nil {
		return nil, err
	} else if present {
		return id, nil
	}

	return nil, nil
}

// nullableIntSetting читает необязательный целочисленный идентификатор: отсутствие ключа, явный null и число различаются.
func nullableIntSetting(snapshot workconfig.Snapshot, key workconfig.Key) (*int, bool, error) {
	raw, ok := snapshot.Raw(key)
	if !ok {
		return nil, false, nil
	}
	if isJSONNull(raw) {
		return nil, true, nil
	}
	var id int
	if err := json.Unmarshal(raw, &id); err != nil {
		return nil, true, fmt.Errorf("decode setting %q: %w", key, err)
	}
	if id <= 0 {
		return nil, true, fmt.Errorf("invalid id %d in setting %q", id, key)
	}
	return &id, true, nil
}

// resolveAutomaticPrinter выбирает подходящий принтер автоматически и возвращает варианты выбора при неоднозначности.
func resolveAutomaticPrinter(setup PrintSetup, template *Template, printType PrintType, printers []Printer) PrintSetup {
	kind := printType.PrinterKind()
	capable := make([]Printer, 0, len(printers))
	online := make([]Printer, 0, len(printers))
	for _, printer := range printers {
		if !printer.Capabilities.Supports(kind) {
			continue
		}
		capable = append(capable, printer)
		if printer.Online {
			online = append(online, printer)
		}
	}
	sortPrinters(capable)
	setup.PrinterOptions = printerOptions(capable)

	switch {
	case len(capable) == 0:
		setup.Status = StatusNeedPrinter
		setup.Reason = fmt.Sprintf("no printer supporting %s", kind)
	case len(online) == 1:
		return checkChosenPrinter(setup, template, online[0])
	case len(online) == 0:
		if len(capable) == 1 {
			return checkChosenPrinter(setup, template, capable[0])
		}
		setup.Status = StatusPrinterUnavailable
		setup.Reason = fmt.Sprintf("no online printer supporting %s", kind)
	default:
		setup.Status = StatusNeedPrinter
		setup.Reason = fmt.Sprintf("multiple printers supporting %s; choose a printer", kind)
	}
	return setup
}

// checkChosenPrinter проверяет выбранный принтер на совместимость, доступность и совпадение загруженного носителя.
func checkChosenPrinter(setup PrintSetup, template *Template, printer Printer) PrintSetup {
	setup.PrinterID = intPtr(printer.ID)
	setup.PrinterName = printer.Name

	kind := setup.PrintType.PrinterKind()
	if !printer.Capabilities.Supports(kind) {
		setup.Status = StatusMismatch
		setup.Reason = fmt.Sprintf("printer %q does not support %s", printer.Name, kind)
		return setup
	}
	if !printer.Online {
		setup.Status = StatusPrinterUnavailable
		setup.Reason = fmt.Sprintf("printer %q is offline", printer.Name)
		return setup
	}

	required := expectedMedia(template, setup.PrintType)
	if printer.LoadedMedia == nil {
		setup.Status = StatusNeedMedia
		setup.Reason = "printer media is unknown"
		return setup
	}
	if !printer.LoadedMedia.matches(required) {
		setup.Status = StatusMismatch
		setup.Reason = fmt.Sprintf(
			"printer %q has media %s, template requires %s",
			printer.Name, formatMedia(*printer.LoadedMedia), formatMedia(required),
		)
		return setup
	}

	setup.Status = StatusReady
	setup.Reason = ""
	return setup
}

// findPrinter ищет принтер по идентификатору в срезе каталога.
func findPrinter(printers []Printer, id int) *Printer {
	for i := range printers {
		if printers[i].ID == id {
			return &printers[i]
		}
	}
	return nil
}

// sortPrinters сортирует принтеры по возрастанию идентификатора.
func sortPrinters(printers []Printer) {
	sort.Slice(printers, func(i, j int) bool {
		return printers[i].ID < printers[j].ID
	})
}

// printerOptions преобразует принтеры в варианты выбора для интерфейса.
func printerOptions(printers []Printer) []PrinterOption {
	res := make([]PrinterOption, 0, len(printers))
	for _, printer := range printers {
		res = append(res, PrinterOption{
			ID:     printer.ID,
			Name:   printer.Name,
			Online: printer.Online,
		})
	}
	return res
}

// isJSONNull проверяет, что сырое JSON-значение является явным null.
func isJSONNull(raw json.RawMessage) bool {
	return string(bytesTrimSpace(raw)) == "null"
}

// bytesTrimSpace удаляет пробельные ASCII-символы с краёв байтового среза.
func bytesTrimSpace(raw []byte) []byte {
	start := 0
	for start < len(raw) && isSpace(raw[start]) {
		start++
	}
	end := len(raw)
	for end > start && isSpace(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

// isSpace сообщает, является ли байт пробельным символом JSON.
func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// intPtr возвращает указатель на переданное целое число.
func intPtr(v int) *int {
	return &v
}
