package workconfig

import (
	"context"
	"errors"
	"fmt"
)

// Common — API общей конфигурации: база, пресеты и их привязка к рабочим местам.
// Обычный код функций должен зависеть от Service.
type Common struct {
	store Store
}

// NewCommon создаёт API управления базой, пресетами и их привязкой к рабочим местам.
func NewCommon(store Store) *Common {
	return &Common{store: store}
}

// GetBase возвращает копию базовых настроек.
func (c *Common) GetBase(ctx context.Context) (Values, error) {
	base, err := c.store.GetBase(ctx)
	if err != nil {
		return nil, fmt.Errorf("get base settings: %w", err)
	}
	return cloneValues(base), nil
}

// SetBase добавляет или обновляет ключи в базовых настройках.
func (c *Common) SetBase(ctx context.Context, patch Patch) error {
	patchValues, err := encodePatch(patch)
	if err != nil {
		return err
	}
	values, err := c.store.GetBase(ctx)
	if err != nil {
		return fmt.Errorf("get base settings: %w", err)
	}
	merged := cloneValues(values)
	for key, raw := range patchValues {
		merged[key] = raw
	}
	if err := c.store.SetBase(ctx, merged); err != nil {
		return fmt.Errorf("set base settings: %w", err)
	}
	return nil
}

// ResetBase удаляет указанные ключи из базы,
// а при отсутствии аргументов очищает базовые настройки полностью.
func (c *Common) ResetBase(ctx context.Context, keys ...Key) error {
	values, err := c.store.GetBase(ctx)
	if err != nil {
		return fmt.Errorf("get base settings: %w", err)
	}
	res := cloneValues(values)
	if len(keys) == 0 {
		res = Values{}
	} else {
		for _, key := range keys {
			delete(res, key)
		}
	}
	if err := c.store.SetBase(ctx, res); err != nil {
		return fmt.Errorf("set base settings: %w", err)
	}
	return nil
}

// ListPresets возвращает список пресетов.
func (c *Common) ListPresets(ctx context.Context) ([]Preset, error) {
	presets, err := c.store.ListPresets(ctx)
	if err != nil {
		return nil, fmt.Errorf("list presets: %w", err)
	}
	return presets, nil
}

// GetPreset возвращает пресет по идентификатору.
func (c *Common) GetPreset(ctx context.Context, id int) (*Preset, error) {
	preset, err := c.store.GetPreset(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("preset %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get preset %d: %w", id, err)
	}
	return preset, nil
}

// CreatePreset создаёт пресет с именем и разреженным набором значений.
func (c *Common) CreatePreset(ctx context.Context, name string, patch Patch) (*Preset, error) {
	if name == "" {
		return nil, ErrInvalidPreset
	}
	values, err := encodePatch(patch)
	if err != nil {
		return nil, err
	}
	preset, err := c.store.CreatePreset(ctx, name, values)
	if err != nil {
		return nil, fmt.Errorf("create preset: %w", err)
	}
	return preset, nil
}

// ReplacePreset полностью заменяет имя и значения пресета.
func (c *Common) ReplacePreset(ctx context.Context, id int, name string, patch Patch) (*Preset, error) {
	if name == "" {
		return nil, ErrInvalidPreset
	}
	values, err := encodePatch(patch)
	if err != nil {
		return nil, err
	}
	if err := c.store.UpdatePreset(ctx, id, name, values); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("preset %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("update preset %d: %w", id, err)
	}
	return &Preset{ID: id, Name: name, Values: values}, nil
}

// DeletePreset удаляет пресет; ссылки рабочих мест на него снимаются хранилищем.
func (c *Common) DeletePreset(ctx context.Context, id int) error {
	if err := c.store.DeletePreset(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("preset %d: %w", id, ErrNotFound)
		}
		return fmt.Errorf("delete preset %d: %w", id, err)
	}
	return nil
}

// LinkPresetToDefault привязывает неявное рабочее место пользователя к пресету
// для наследования будущих изменений; nil снимает привязку.
func (c *Common) LinkPresetToDefault(ctx context.Context, userID int, presetID *int) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	if err := ensurePreset(c.store, ctx, presetID); err != nil {
		return err
	}
	return c.setWorkplacePreset(ctx, Subject{UserID: userID}, presetID)
}

// LinkPresetToZone привязывает рабочее место зоны к пресету; nil снимает привязку.
func (c *Common) LinkPresetToZone(ctx context.Context, zoneID int, presetID *int) error {
	if err := ensurePreset(c.store, ctx, presetID); err != nil {
		return err
	}
	return c.setWorkplacePreset(ctx, Subject{ZoneID: &zoneID}, presetID)
}

// CopyPresetToDefault копирует значения пресета в рабочее место пользователя
// как независимые переопределения; будущие изменения пресета на копию не влияют.
func (c *Common) CopyPresetToDefault(ctx context.Context, userID, presetID int) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	return c.copyPreset(ctx, Subject{UserID: userID}, presetID)
}

// CopyPresetToZone копирует значения пресета в рабочее место зоны как независимые переопределения.
func (c *Common) CopyPresetToZone(ctx context.Context, zoneID, presetID int) error {
	return c.copyPreset(ctx, Subject{ZoneID: &zoneID}, presetID)
}

// setWorkplacePreset меняет привязку рабочего места к пресету
// и удаляет опустевшее рабочее место без пресета.
func (c *Common) setWorkplacePreset(ctx context.Context, subject Subject, presetID *int) error {
	service := NewService(c.store)
	workplace, err := service.findContextWorkplace(ctx, subject)
	if err != nil {
		return err
	}
	if workplace == nil {
		if presetID == nil {
			return nil
		}
		workplace, err = service.ensureWorkplace(ctx, subject)
		if err != nil {
			return err
		}
	}
	workplace.PresetID = presetID
	if len(workplace.Values) == 0 && presetID == nil {
		return c.store.DeleteWorkplace(ctx, workplace.ID)
	}
	if err := c.store.UpdateWorkplace(ctx, *workplace); err != nil {
		return fmt.Errorf("update workplace %d: %w", workplace.ID, err)
	}
	return nil
}

// copyPreset заменяет переопределения рабочего места копией значений пресета
// и снимает привязку к нему.
func (c *Common) copyPreset(ctx context.Context, subject Subject, presetID int) error {
	preset, err := c.store.GetPreset(ctx, presetID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("preset %d: %w", presetID, ErrNotFound)
		}
		return fmt.Errorf("get preset %d: %w", presetID, err)
	}
	service := NewService(c.store)
	workplace, err := service.findContextWorkplace(ctx, subject)
	if err != nil {
		return err
	}
	if workplace == nil {
		workplace, err = service.ensureWorkplace(ctx, subject)
		if err != nil {
			return err
		}
	}
	workplace.PresetID = nil
	workplace.Values = cloneValues(preset.Values)
	if len(workplace.Values) == 0 {
		return c.store.DeleteWorkplace(ctx, workplace.ID)
	}
	if err := c.store.UpdateWorkplace(ctx, *workplace); err != nil {
		return fmt.Errorf("update workplace %d: %w", workplace.ID, err)
	}
	return nil
}

// ensurePreset проверяет существование пресета, если он задан.
func ensurePreset(store Store, ctx context.Context, presetID *int) error {
	if presetID == nil {
		return nil
	}
	if _, err := store.GetPreset(ctx, *presetID); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("preset %d: %w", *presetID, ErrNotFound)
		}
		return fmt.Errorf("get preset %d: %w", *presetID, err)
	}
	return nil
}
