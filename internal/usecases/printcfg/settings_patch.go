package printcfg

import (
	"context"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

// SettingsPatch описывает точечное изменение настроек печати в одном слое.
// Отсутствие поля означает «не менять».
type SettingsPatch struct {
	Printers   map[PrinterKind]PrinterPatch
	PrintTypes map[PrintType]PrintTypePatch
}

// PrintTypePatch изменяет настройки одного типа печати.
type PrintTypePatch struct {
	Printer  *PrinterPatch
	Template *TemplatePatch
}

// PrinterPatch задаёт состояние настройки принтера: unset, auto или set с идентификатором.
type PrinterPatch struct {
	State     SettingState
	PrinterID *int
}

// TemplatePatch задаёт состояние настройки шаблона: unset, disabled или set с идентификатором.
type TemplatePatch struct {
	State      SettingState
	TemplateID *int
}

// resolvedSettingsPatch — проверенные операции записи для workconfig.
type resolvedSettingsPatch struct {
	values workconfig.Patch
	reset  []workconfig.Key
}

// UpdateBasePrintSettings проверяет и применяет изменения к базовому слою.
func (p *Service) UpdateBasePrintSettings(ctx context.Context, patch SettingsPatch) (*PrintSettings, error) {
	if p.settings == nil {
		return nil, errors.New("printcfg: settings service is not configured")
	}
	if p.base == nil {
		return nil, errors.New("printcfg: base settings are not configured")
	}
	ops, err := p.resolveSettingsPatch(ctx, patch)
	if err != nil {
		return nil, err
	}
	if len(ops.values) > 0 {
		if err := p.base.SetBase(ctx, ops.values); err != nil {
			return nil, fmt.Errorf("set base print settings: %w", err)
		}
	}
	if len(ops.reset) > 0 {
		if err := p.base.ResetBase(ctx, ops.reset...); err != nil {
			return nil, fmt.Errorf("reset base print settings: %w", err)
		}
	}
	return p.GetBasePrintSettings(ctx)
}

// UpdateUserPrintSettings проверяет и применяет изменения к пользовательскому набору по умолчанию.
func (p *Service) UpdateUserPrintSettings(
	ctx context.Context,
	userID int,
	patch SettingsPatch,
) (*PrintSettings, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id is required", ErrInvalidSetting)
	}
	if p.settings == nil {
		return nil, errors.New("printcfg: settings service is not configured")
	}
	ops, err := p.resolveSettingsPatch(ctx, patch)
	if err != nil {
		return nil, err
	}
	if len(ops.values) > 0 {
		if err := p.settings.SetDefault(ctx, userID, ops.values); err != nil {
			return nil, fmt.Errorf("set user print settings: %w", err)
		}
	}
	if len(ops.reset) > 0 {
		if err := p.settings.ResetDefault(ctx, userID, ops.reset...); err != nil {
			return nil, fmt.Errorf("reset user print settings: %w", err)
		}
	}
	return p.GetUserPrintSettings(ctx, userID)
}

// resolveSettingsPatch проверяет все операции до записи в хранилище.
func (p *Service) resolveSettingsPatch(
	ctx context.Context,
	patch SettingsPatch,
) (*resolvedSettingsPatch, error) {
	ops := &resolvedSettingsPatch{values: workconfig.Patch{}}

	for kind, printerPatch := range patch.Printers {
		if !kind.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidPrinterKind, kind)
		}
		key := KeyPrinterForKind(kind)
		value, reset, err := p.resolvePrinterPatch(ctx, kind, printerPatch)
		if err != nil {
			return nil, err
		}
		storePatchOp(ops, key, value, reset)
	}

	for printType, typePatch := range patch.PrintTypes {
		if !printType.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidPrintType, printType)
		}
		if typePatch.Printer != nil {
			key := KeyPrinterForType(printType)
			value, reset, err := p.resolvePrinterPatch(ctx, printType.PrinterKind(), *typePatch.Printer)
			if err != nil {
				return nil, err
			}
			storePatchOp(ops, key, value, reset)
		}
		if typePatch.Template != nil {
			key := KeyTemplateForType(printType)
			value, reset, err := p.resolveTemplatePatch(ctx, printType, *typePatch.Template)
			if err != nil {
				return nil, err
			}
			storePatchOp(ops, key, value, reset)
		}
	}
	return ops, nil
}

// storePatchOp раскладывает операцию на запись значения или сброс ключа.
func storePatchOp(ops *resolvedSettingsPatch, key workconfig.Key, value any, reset bool) {
	if reset {
		ops.reset = append(ops.reset, key)
		return
	}
	ops.values[key] = value
}

// resolvePrinterPatch проверяет значение принтера для вида устройства или типа печати.
func (p *Service) resolvePrinterPatch(
	ctx context.Context,
	kind PrinterKind,
	patch PrinterPatch,
) (value any, reset bool, err error) {
	switch patch.State {
	case SettingUnset:
		return nil, true, nil
	case SettingAuto:
		return nil, false, nil
	case SettingSet:
		if patch.PrinterID == nil || *patch.PrinterID <= 0 {
			return nil, false, fmt.Errorf("%w: printer id is required", ErrInvalidSetting)
		}
		if err := p.validateKindPrinter(ctx, kind, patch.PrinterID); err != nil {
			return nil, false, err
		}
		return *patch.PrinterID, false, nil
	default:
		return nil, false, fmt.Errorf("%w: unsupported printer state %q", ErrInvalidSetting, patch.State)
	}
}

// resolveTemplatePatch проверяет значение шаблона для типа печати.
func (p *Service) resolveTemplatePatch(
	ctx context.Context,
	printType PrintType,
	patch TemplatePatch,
) (value any, reset bool, err error) {
	switch patch.State {
	case SettingUnset:
		return nil, true, nil
	case SettingDisabled:
		return nil, false, nil
	case SettingSet:
		if patch.TemplateID == nil || *patch.TemplateID <= 0 {
			return nil, false, fmt.Errorf("%w: template id is required", ErrInvalidSetting)
		}
		if p.templates == nil {
			return nil, false, errors.New("printcfg: template catalog is not configured")
		}
		if _, err := p.getTemplate(ctx, *patch.TemplateID, printType); err != nil {
			return nil, false, err
		}
		return *patch.TemplateID, false, nil
	default:
		return nil, false, fmt.Errorf("%w: unsupported template state %q", ErrInvalidSetting, patch.State)
	}
}
