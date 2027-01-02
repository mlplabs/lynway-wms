package printcfg

import (
	"context"
	"fmt"
	"sort"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

// UserSettings отражает обычные настройки принтеров, показываемые в интерфейсе.
type UserSettings struct {
	ThermalPrinterID  *int
	DocumentPrinterID *int
}

// SetUserPrinter сохраняет принтер для вида устройства в пользовательском наборе по умолчанию; nil означает явный автоматический выбор.
func (p *Service) SetUserPrinter(
	ctx context.Context,
	userID int,
	kind PrinterKind,
	printerID *int,
) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrinterKind, kind)
	}
	if printerID != nil {
		if *printerID <= 0 {
			return fmt.Errorf("%w: invalid id %d", ErrPrinterNotFound, *printerID)
		}
		printers, err := p.listPrinters(ctx)
		if err != nil {
			return err
		}
		printer := findPrinter(printers, *printerID)
		if printer == nil {
			return fmt.Errorf("%w: %d", ErrPrinterNotFound, *printerID)
		}
		if !printer.Capabilities.Supports(kind) {
			return fmt.Errorf(
				"%w: printer %d does not support %s",
				ErrPrinterIncompatible, *printerID, kind,
			)
		}
	}
	// В режиме без авторизации (zero config) нет записи пользователя, к которой можно привязать настройку.
	if userID <= 0 {
		return nil
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.SetDefault(ctx, userID, workconfig.Patch{
		KeyPrinterForKind(kind): nullablePatchValue(printerID),
	})
}

// ResetUserPrinter удаляет пользовательское переопределение принтера для вида устройства.
func (p *Service) ResetUserPrinter(ctx context.Context, userID int, kind PrinterKind) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrinterKind, kind)
	}
	if userID <= 0 {
		return nil
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.ResetDefault(ctx, userID, KeyPrinterForKind(kind))
}

// SetPrintTypePrinter назначает принтер для типа печати в пользовательском наборе; nil означает явный автоматический выбор.
func (p *Service) SetPrintTypePrinter(
	ctx context.Context,
	subject workconfig.Subject,
	printType PrintType,
	printerID *int,
) error {
	if !printType.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
	}
	kind := printType.PrinterKind()
	if printerID != nil {
		if *printerID <= 0 {
			return fmt.Errorf("%w: invalid id %d", ErrPrinterNotFound, *printerID)
		}
		printers, err := p.listPrinters(ctx)
		if err != nil {
			return err
		}
		printer := findPrinter(printers, *printerID)
		if printer == nil {
			return fmt.Errorf("%w: %d", ErrPrinterNotFound, *printerID)
		}
		if !printer.Capabilities.Supports(kind) {
			return fmt.Errorf(
				"%w: printer %d does not support %s",
				ErrPrinterIncompatible, *printerID, kind,
			)
		}
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.SetDefault(ctx, subject.UserID, workconfig.Patch{
		KeyPrinterForType(printType): nullablePatchValue(printerID),
	})
}

// RememberPrinter запоминает выбранный пользователем принтер для типа печати в пользовательском наборе.
func (p *Service) RememberPrinter(
	ctx context.Context,
	subject workconfig.Subject,
	printType PrintType,
	printerID int,
) error {
	if printerID <= 0 {
		return fmt.Errorf("%w: invalid id %d", ErrPrinterNotFound, printerID)
	}
	return p.SetPrintTypePrinter(ctx, subject, printType, &printerID)
}

// ResetPrintTypePrinter удаляет назначение принтера для типа печати в пользовательском наборе.
func (p *Service) ResetPrintTypePrinter(
	ctx context.Context,
	subject workconfig.Subject,
	printType PrintType,
) error {
	if !printType.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.ResetDefault(ctx, subject.UserID, KeyPrinterForType(printType))
}

// SetPrintTypeTemplate задаёт шаблон для типа печати в пользовательском наборе; nil означает явное отключение шаблона.
func (p *Service) SetPrintTypeTemplate(
	ctx context.Context,
	subject workconfig.Subject,
	printType PrintType,
	templateID *int,
) error {
	if !printType.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
	}
	if templateID != nil {
		if *templateID <= 0 {
			return fmt.Errorf("%w: invalid id %d", ErrTemplateNotFound, *templateID)
		}
		if p.templates == nil {
			return fmt.Errorf("printcfg: template catalog is not configured")
		}
		if _, err := p.getTemplate(ctx, *templateID, printType); err != nil {
			return err
		}
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.SetDefault(ctx, subject.UserID, workconfig.Patch{
		KeyTemplateForType(printType): nullablePatchValue(templateID),
	})
}

// ResetPrintTypeTemplate удаляет переопределение шаблона для типа печати в пользовательском наборе.
func (p *Service) ResetPrintTypeTemplate(
	ctx context.Context,
	subject workconfig.Subject,
	printType PrintType,
) error {
	if !printType.Valid() {
		return fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
	}
	if p.settings == nil {
		return fmt.Errorf("printcfg: settings service is not configured")
	}
	return p.settings.ResetDefault(ctx, subject.UserID, KeyTemplateForType(printType))
}

// GetUserSettings возвращает эффективные пользовательские настройки принтеров для обычного интерфейса.
func (p *Service) GetUserSettings(ctx context.Context, userID int) (UserSettings, error) {
	return p.getUserSettings(ctx, workconfig.Subject{UserID: userID})
}

// UpdateUserSettings проверяет и сохраняет обе обычные настройки принтеров пользователя.
func (p *Service) UpdateUserSettings(
	ctx context.Context,
	userID int,
	thermalPrinterID *int,
	documentPrinterID *int,
) (UserSettings, error) {
	if err := p.validateKindPrinter(ctx, Thermal, thermalPrinterID); err != nil {
		return UserSettings{}, err
	}
	if err := p.validateKindPrinter(ctx, Document, documentPrinterID); err != nil {
		return UserSettings{}, err
	}
	if userID <= 0 {
		return p.GetUserSettings(ctx, userID)
	}
	if p.settings == nil {
		return UserSettings{}, fmt.Errorf("printcfg: settings service is not configured")
	}
	err := p.settings.SetDefault(ctx, userID, workconfig.Patch{
		KeyPrinterForKind(Thermal):  nullablePatchValue(thermalPrinterID),
		KeyPrinterForKind(Document): nullablePatchValue(documentPrinterID),
	})
	if err != nil {
		return UserSettings{}, fmt.Errorf("save user printer settings: %w", err)
	}
	return p.GetUserSettings(ctx, userID)
}

// getUserSettings вычисляет эффективные принтеры видов устройств для указанного контекста.
func (p *Service) getUserSettings(ctx context.Context, subject workconfig.Subject) (UserSettings, error) {
	if p.settings == nil {
		return UserSettings{}, fmt.Errorf("printcfg: settings service is not configured")
	}
	snapshot, err := p.settings.Resolve(ctx, subject)
	if err != nil {
		return UserSettings{}, fmt.Errorf("resolve user printer settings: %w", err)
	}
	printers, err := p.listPrinters(ctx)
	if err != nil {
		return UserSettings{}, err
	}

	thermal, err := effectiveKindPrinter(snapshot, printers, Thermal)
	if err != nil {
		return UserSettings{}, err
	}
	document, err := effectiveKindPrinter(snapshot, printers, Document)
	if err != nil {
		return UserSettings{}, err
	}
	return UserSettings{
		ThermalPrinterID:  thermal,
		DocumentPrinterID: document,
	}, nil
}

// effectiveKindPrinter берёт назначенный принтер из настроек или выбирает принтер по умолчанию для вида устройства.
func effectiveKindPrinter(
	snapshot workconfig.Snapshot,
	printers []Printer,
	kind PrinterKind,
) (*int, error) {
	id, present, err := nullableIntSetting(snapshot, KeyPrinterForKind(kind))
	if err != nil {
		return nil, err
	}
	if present && id != nil {
		if printer := findPrinter(printers, *id); printer != nil && printer.Capabilities.Supports(kind) {
			return intPtr(printer.ID), nil
		}
	}
	return defaultPrinter(printers, kind), nil
}

// defaultPrinter выбирает принтер по умолчанию для вида устройства с учётом типа и доступности.
func defaultPrinter(printers []Printer, kind PrinterKind) *int {
	sorted := make([]Printer, 0, len(printers))
	for _, printer := range printers {
		if printer.Capabilities.Supports(kind) {
			sorted = append(sorted, printer)
		}
	}
	sort.Slice(sorted, func(i, j int) bool {
		scoreI := printerScore(sorted[i], kind)
		scoreJ := printerScore(sorted[j], kind)
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		return sorted[i].ID < sorted[j].ID
	})
	if len(sorted) == 0 {
		return nil
	}
	id := sorted[0].ID
	return &id
}

// printerScore вычисляет приоритет принтера при автоматическом выборе.
func printerScore(printer Printer, kind PrinterKind) int {
	score := 0
	for _, supported := range printer.Capabilities.Kinds {
		if supported == kind {
			score += 2
			break
		}
	}
	if printer.Online {
		score++
	}
	return score
}

// validateKindPrinter проверяет существование принтера и поддержку им указанного вида устройства.
func (p *Service) validateKindPrinter(ctx context.Context, kind PrinterKind, printerID *int) error {
	if printerID == nil {
		return nil
	}
	if *printerID <= 0 {
		return fmt.Errorf("%w: invalid id %d", ErrPrinterNotFound, *printerID)
	}
	printers, err := p.listPrinters(ctx)
	if err != nil {
		return err
	}
	printer := findPrinter(printers, *printerID)
	if printer == nil {
		return fmt.Errorf("%w: %d", ErrPrinterNotFound, *printerID)
	}
	if !printer.Capabilities.Supports(kind) {
		return fmt.Errorf(
			"%w: printer %d does not support %s",
			ErrPrinterIncompatible, *printerID, kind,
		)
	}
	return nil
}

// listPrinters получает список принтеров из каталога.
func (p *Service) listPrinters(ctx context.Context) ([]Printer, error) {
	if p.printers == nil {
		return nil, fmt.Errorf("printcfg: printer catalog is not configured")
	}
	printers, err := p.printers.ListPrinters(ctx)
	if err != nil {
		return nil, fmt.Errorf("list printers: %w", err)
	}
	return printers, nil
}

// nullablePatchValue превращает необязательный идентификатор в значение патча, где nil означает явный null.
func nullablePatchValue(id *int) any {
	if id == nil {
		return nil
	}
	return *id
}
