package printcfg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

// SettingState описывает собственное значение настройки в слое:
// ключ отсутствует, явный null (авто/отключено), конкретное значение или повреждённое значение.
type SettingState string

const (
	SettingUnset    SettingState = "unset"
	SettingAuto     SettingState = "auto"
	SettingDisabled SettingState = "disabled"
	SettingSet      SettingState = "set"
	SettingInvalid  SettingState = "invalid"
)

// ValueSource показывает, откуда взято эффективное значение настройки.
type ValueSource string

const (
	SourceNone ValueSource = "none"
	SourceBase ValueSource = "base"
	SourceUser ValueSource = "user"
	SourceAuto ValueSource = "auto"
)

// PrinterOwn — собственное значение принтера в выбранном слое.
type PrinterOwn struct {
	State     SettingState
	PrinterID *int
}

// TemplateOwn — собственное значение шаблона в выбранном слое.
type TemplateOwn struct {
	State      SettingState
	TemplateID *int
}

// EffectivePrinter — итоговый принтер с источником значения.
// Для автоматического выбора PrinterID заполнен, если выбор однозначен.
type EffectivePrinter struct {
	State     SettingState
	PrinterID *int
	Name      string
	Source    ValueSource
}

// EffectiveTemplate — итоговый шаблон типа печати с источником значения.
type EffectiveTemplate struct {
	State      SettingState
	TemplateID *int
	Source     ValueSource
}

// PrinterSettingStatus — состояние настройки принтера для интерфейса.
type PrinterSettingStatus string

const (
	PrinterStatusOK           PrinterSettingStatus = "ok"
	PrinterStatusNeedPrinter  PrinterSettingStatus = "need_printer"
	PrinterStatusNotFound     PrinterSettingStatus = "not_found"
	PrinterStatusIncompatible PrinterSettingStatus = "incompatible"
	PrinterStatusUnavailable  PrinterSettingStatus = "unavailable"
	PrinterStatusNeedMedia    PrinterSettingStatus = "need_media"
	PrinterStatusMismatch     PrinterSettingStatus = "mismatch"
	PrinterStatusInvalidValue PrinterSettingStatus = "invalid"
)

// TemplateSettingStatus — состояние настройки шаблона для интерфейса.
type TemplateSettingStatus string

const (
	TemplateStatusOK           TemplateSettingStatus = "ok"
	TemplateStatusNeedTemplate TemplateSettingStatus = "need_template"
	TemplateStatusDisabled     TemplateSettingStatus = "disabled"
	TemplateStatusNotFound     TemplateSettingStatus = "not_found"
	TemplateStatusTypeMismatch TemplateSettingStatus = "type_mismatch"
	TemplateStatusInvalid      TemplateSettingStatus = "invalid"
)

// PrinterKindSettings описывает настройку принтера для вида устройства.
type PrinterKindSettings struct {
	Own       PrinterOwn
	Effective EffectivePrinter
	Status    PrinterSettingStatus
	Reason    string
}

// PrintTypePrinterSettings описывает принтер конкретного типа печати.
type PrintTypePrinterSettings struct {
	Own       PrinterOwn
	Effective EffectivePrinter
	Status    PrinterSettingStatus
	Reason    string
}

// PrintTypeTemplateSettings описывает шаблон конкретного типа печати.
type PrintTypeTemplateSettings struct {
	Own       TemplateOwn
	Effective EffectiveTemplate
	Status    TemplateSettingStatus
	Reason    string
}

// PrintTypeSettings объединяет настройки шаблона и принтера одного типа печати.
type PrintTypeSettings struct {
	PrintType PrintType
	Printer   PrintTypePrinterSettings
	Template  PrintTypeTemplateSettings
	Status    Status
	Reason    string
}

// PrintSettings — разреженные собственные значения слоя и эффективные значения
// для экрана настроек печати.
type PrintSettings struct {
	Scope      string
	UserID     int
	Printers   map[PrinterKind]PrinterKindSettings
	PrintTypes []PrintTypeSettings
}

// GetBasePrintSettings возвращает собственные значения базы и эффективные
// значения, которые получаются только из базового слоя.
func (p *Service) GetBasePrintSettings(ctx context.Context) (*PrintSettings, error) {
	if p.settings == nil {
		return nil, errors.New("printcfg: settings service is not configured")
	}
	if p.base == nil {
		return nil, errors.New("printcfg: base settings are not configured")
	}
	baseValues, err := p.base.GetBase(ctx)
	if err != nil {
		return nil, fmt.Errorf("get base print settings: %w", err)
	}
	snapshot, err := p.settings.Resolve(ctx, workconfig.Subject{})
	if err != nil {
		return nil, fmt.Errorf("resolve base print settings: %w", err)
	}
	return p.buildPrintSettings(ctx, snapshot, baseValues, "base", 0)
}

// GetUserPrintSettings возвращает собственные переопределения пользователя
// и эффективные значения с учётом базы и пользовательского набора.
func (p *Service) GetUserPrintSettings(ctx context.Context, userID int) (*PrintSettings, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id is required", ErrInvalidSetting)
	}
	if p.settings == nil {
		return nil, errors.New("printcfg: settings service is not configured")
	}
	subject := workconfig.Subject{UserID: userID}
	own, err := p.settings.OwnValues(ctx, subject)
	if err != nil {
		return nil, fmt.Errorf("get user print settings: %w", err)
	}
	snapshot, err := p.settings.Resolve(ctx, subject)
	if err != nil {
		return nil, fmt.Errorf("resolve user print settings: %w", err)
	}
	return p.buildPrintSettings(ctx, snapshot, own, "user", userID)
}

// buildPrintSettings собирает представление настроек печати для слоя.
func (p *Service) buildPrintSettings(
	ctx context.Context,
	snapshot workconfig.Snapshot,
	own workconfig.Values,
	scope string,
	userID int,
) (*PrintSettings, error) {
	printers, err := p.listPrinters(ctx)
	if err != nil {
		return nil, err
	}

	res := &PrintSettings{
		Scope:      scope,
		UserID:     userID,
		Printers:   make(map[PrinterKind]PrinterKindSettings, 2),
		PrintTypes: make([]PrintTypeSettings, 0, len(AllPrintTypes())),
	}

	for _, kind := range []PrinterKind{Thermal, Document} {
		res.Printers[kind] = buildKindPrinterSettings(snapshot, own, printers, kind)
	}
	for _, printType := range AllPrintTypes() {
		res.PrintTypes = append(res.PrintTypes, p.buildPrintTypeSettings(ctx, snapshot, own, printers, printType))
	}
	return res, nil
}

// buildKindPrinterSettings вычисляет собственное и эффективное значение принтера вида устройства.
func buildKindPrinterSettings(
	snapshot workconfig.Snapshot,
	own workconfig.Values,
	printers []Printer,
	kind PrinterKind,
) PrinterKindSettings {
	key := KeyPrinterForKind(kind)
	ownValue := readPrinterOwn(own, key)

	effective := EffectivePrinter{State: SettingAuto, Source: SourceAuto}
	var configured *int
	invalid := false

	if raw, ok := snapshot.Raw(key); ok {
		effective.Source = sourceFromSnapshot(snapshot.Source(key))
		if isJSONNull(raw) {
			effective.State = SettingAuto
		} else if id, err := decodePositiveID(raw); err != nil {
			effective.State = SettingInvalid
			invalid = true
		} else {
			configured = &id
			effective.State = SettingSet
			effective.PrinterID = &id
		}
	}

	if invalid {
		return PrinterKindSettings{
			Own:       ownValue,
			Effective: effective,
			Status:    PrinterStatusInvalidValue,
			Reason:    fmt.Sprintf("invalid printer setting %q", key),
		}
	}

	status, reason, resolvedID, name := evaluatePrinter(printers, kind, configured, nil)
	if configured == nil {
		effective.PrinterID = resolvedID
	}
	effective.Name = name
	return PrinterKindSettings{
		Own:       ownValue,
		Effective: effective,
		Status:    status,
		Reason:    reason,
	}
}

// buildPrintTypeSettings вычисляет настройки шаблона и принтера для типа печати.
func (p *Service) buildPrintTypeSettings(
	ctx context.Context,
	snapshot workconfig.Snapshot,
	own workconfig.Values,
	printers []Printer,
	printType PrintType,
) PrintTypeSettings {
	res := PrintTypeSettings{PrintType: printType}

	templateSetting, template := p.evaluateTemplateSetting(ctx, snapshot, printType)
	templateSetting.Own = readTemplateOwn(own, KeyTemplateForType(printType))
	res.Template = templateSetting

	ownPrinter := readPrinterOwn(own, KeyPrinterForType(printType))
	configured, state, source, decodeErr := effectivePrinterSelection(snapshot, printType)
	effective := EffectivePrinter{State: state, Source: source}

	if decodeErr != nil {
		effective.State = SettingInvalid
		res.Printer = PrintTypePrinterSettings{
			Own:       ownPrinter,
			Effective: effective,
			Status:    PrinterStatusInvalidValue,
			Reason:    decodeErr.Error(),
		}
	} else {
		var expected *Media
		if template != nil {
			media := expectedMedia(template, printType)
			expected = &media
		}
		status, reason, resolvedID, name := evaluatePrinter(
			printers, printType.PrinterKind(), configured, expected,
		)
		if configured != nil {
			effective.PrinterID = configured
		} else {
			effective.PrinterID = resolvedID
		}
		effective.Name = name
		res.Printer = PrintTypePrinterSettings{
			Own:       ownPrinter,
			Effective: effective,
			Status:    status,
			Reason:    reason,
		}
	}

	res.Status, res.Reason = overallPrintTypeStatus(res.Template, res.Printer)
	return res
}

// effectivePrinterSelection выбирает ключ принтера по цепочке тип печати → вид устройства.
// Явный null останавливает цепочку и означает автоматический выбор.
func effectivePrinterSelection(
	snapshot workconfig.Snapshot,
	printType PrintType,
) (configured *int, state SettingState, source ValueSource, err error) {
	keys := []workconfig.Key{
		KeyPrinterForType(printType),
		KeyPrinterForKind(printType.PrinterKind()),
	}
	for _, key := range keys {
		raw, ok := snapshot.Raw(key)
		if !ok {
			continue
		}
		source = sourceFromSnapshot(snapshot.Source(key))
		if isJSONNull(raw) {
			return nil, SettingAuto, source, nil
		}
		id, decodeErr := decodePositiveID(raw)
		if decodeErr != nil {
			return nil, SettingInvalid, source, fmt.Errorf("decode setting %q: %w", key, decodeErr)
		}
		return &id, SettingSet, source, nil
	}
	return nil, SettingAuto, SourceAuto, nil
}

// evaluateTemplateSetting проверяет эффективную настройку шаблона и ссылку на шаблон.
func (p *Service) evaluateTemplateSetting(
	ctx context.Context,
	snapshot workconfig.Snapshot,
	printType PrintType,
) (PrintTypeTemplateSettings, *Template) {
	key := KeyTemplateForType(printType)
	effective := EffectiveTemplate{State: SettingUnset, Source: SourceNone}

	raw, ok := snapshot.Raw(key)
	if !ok {
		return PrintTypeTemplateSettings{
			Effective: effective,
			Status:    TemplateStatusNeedTemplate,
			Reason:    fmt.Sprintf("no template configured for %s", printType),
		}, nil
	}
	effective.Source = sourceFromSnapshot(snapshot.Source(key))

	if isJSONNull(raw) {
		effective.State = SettingDisabled
		return PrintTypeTemplateSettings{
			Effective: effective,
			Status:    TemplateStatusDisabled,
			Reason:    fmt.Sprintf("template is explicitly unset for %s", printType),
		}, nil
	}

	id, err := decodePositiveID(raw)
	if err != nil {
		effective.State = SettingInvalid
		return PrintTypeTemplateSettings{
			Effective: effective,
			Status:    TemplateStatusInvalid,
			Reason:    fmt.Sprintf("decode setting %q: %v", key, err),
		}, nil
	}

	effective.State = SettingSet
	effective.TemplateID = &id
	template, err := p.getTemplate(ctx, id, printType)
	if err != nil {
		status := TemplateStatusInvalid
		switch {
		case errors.Is(err, ErrTemplateNotFound):
			status = TemplateStatusNotFound
		case errors.Is(err, ErrTemplateIncompatible):
			status = TemplateStatusTypeMismatch
		}
		return PrintTypeTemplateSettings{
			Effective: effective,
			Status:    status,
			Reason:    err.Error(),
		}, nil
	}
	return PrintTypeTemplateSettings{
		Effective: effective,
		Status:    TemplateStatusOK,
	}, template
}

// evaluatePrinter проверяет выбранный или автоматически подобранный принтер.
// expected == nil означает, что шаблон ещё неизвестен и совпадение носителя не проверяется.
func evaluatePrinter(
	printers []Printer,
	kind PrinterKind,
	configured *int,
	expected *Media,
) (status PrinterSettingStatus, reason string, resolvedID *int, name string) {
	if configured != nil {
		printer := findPrinter(printers, *configured)
		if printer == nil {
			id := *configured
			return PrinterStatusNotFound, fmt.Sprintf("printer %d not found", *configured), &id, ""
		}
		id := printer.ID
		if !printer.Capabilities.Supports(kind) {
			return PrinterStatusIncompatible,
				fmt.Sprintf("printer %q does not support %s", printer.Name, kind), &id, printer.Name
		}
		if !printer.Online {
			return PrinterStatusUnavailable,
				fmt.Sprintf("printer %q is offline", printer.Name), &id, printer.Name
		}
		if status, reason := checkPrinterMedia(*printer, expected); status != PrinterStatusOK {
			return status, reason, &id, printer.Name
		}
		return PrinterStatusOK, "", &id, printer.Name
	}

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

	switch {
	case len(capable) == 0:
		return PrinterStatusNeedPrinter, fmt.Sprintf("no printer supporting %s", kind), nil, ""
	case len(online) == 1:
		printer := online[0]
		id := printer.ID
		if status, reason := checkPrinterMedia(printer, expected); status != PrinterStatusOK {
			return status, reason, &id, printer.Name
		}
		return PrinterStatusOK, "", &id, printer.Name
	case len(online) == 0:
		if len(capable) == 1 {
			printer := capable[0]
			id := printer.ID
			return PrinterStatusUnavailable,
				fmt.Sprintf("printer %q is offline", printer.Name), &id, printer.Name
		}
		return PrinterStatusUnavailable, fmt.Sprintf("no online printer supporting %s", kind), nil, ""
	default:
		return PrinterStatusNeedPrinter,
			fmt.Sprintf("multiple printers supporting %s; choose a printer", kind), nil, ""
	}
}

// checkPrinterMedia сверяет загруженный носитель принтера с ожидаемым носителем шаблона.
func checkPrinterMedia(printer Printer, expected *Media) (PrinterSettingStatus, string) {
	if expected == nil {
		return PrinterStatusOK, ""
	}
	if printer.LoadedMedia == nil {
		return PrinterStatusNeedMedia, "printer media is unknown"
	}
	if !printer.LoadedMedia.matches(*expected) {
		return PrinterStatusMismatch, fmt.Sprintf(
			"printer %q has media %s, template requires %s",
			printer.Name, formatMedia(*printer.LoadedMedia), formatMedia(*expected),
		)
	}
	return PrinterStatusOK, ""
}

// overallPrintTypeStatus сводит проблемы шаблона и принтера в общий статус типа печати.
func overallPrintTypeStatus(
	template PrintTypeTemplateSettings,
	printer PrintTypePrinterSettings,
) (Status, string) {
	switch template.Status {
	case TemplateStatusOK:
	case TemplateStatusNeedTemplate, TemplateStatusDisabled:
		return StatusNeedTemplate, template.Reason
	default:
		return StatusTemplateUnavailable, template.Reason
	}

	switch printer.Status {
	case PrinterStatusOK:
		return StatusReady, ""
	case PrinterStatusNeedPrinter:
		return StatusNeedPrinter, printer.Reason
	case PrinterStatusIncompatible, PrinterStatusMismatch, PrinterStatusInvalidValue:
		return StatusMismatch, printer.Reason
	case PrinterStatusNeedMedia:
		return StatusNeedMedia, printer.Reason
	default:
		return StatusPrinterUnavailable, printer.Reason
	}
}

// readPrinterOwn читает собственное значение принтера из разреженного слоя.
func readPrinterOwn(values workconfig.Values, key workconfig.Key) PrinterOwn {
	raw, ok := values[key]
	if !ok {
		return PrinterOwn{State: SettingUnset}
	}
	if isJSONNull(raw) {
		return PrinterOwn{State: SettingAuto}
	}
	id, err := decodePositiveID(raw)
	if err != nil {
		return PrinterOwn{State: SettingInvalid}
	}
	return PrinterOwn{State: SettingSet, PrinterID: &id}
}

// readTemplateOwn читает собственное значение шаблона из разреженного слоя.
func readTemplateOwn(values workconfig.Values, key workconfig.Key) TemplateOwn {
	raw, ok := values[key]
	if !ok {
		return TemplateOwn{State: SettingUnset}
	}
	if isJSONNull(raw) {
		return TemplateOwn{State: SettingDisabled}
	}
	id, err := decodePositiveID(raw)
	if err != nil {
		return TemplateOwn{State: SettingInvalid}
	}
	return TemplateOwn{State: SettingSet, TemplateID: &id}
}

// decodePositiveID декодирует положительный целочисленный идентификатор из JSON.
func decodePositiveID(raw json.RawMessage) (int, error) {
	var id int
	if err := json.Unmarshal(raw, &id); err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, fmt.Errorf("invalid id %d", id)
	}
	return id, nil
}

// sourceFromSnapshot преобразует слой workconfig в источник настройки печати.
func sourceFromSnapshot(source workconfig.Source) ValueSource {
	switch source.Layer {
	case workconfig.LayerBase:
		return SourceBase
	case workconfig.LayerUser:
		return SourceUser
	default:
		return SourceNone
	}
}

// sortedPrinterKinds возвращает виды принтеров в стабильном порядке.
func sortedPrinterKinds() []PrinterKind {
	kinds := []PrinterKind{Thermal, Document}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	return kinds
}
