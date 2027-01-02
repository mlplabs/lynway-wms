package workconfig

import (
	"context"
	"errors"
	"fmt"
)

// Common — API общей конфигурации: база, пресеты и применение пресетов
// к пользовательским наборам. Обычный код функций должен зависеть от Service.
type Common struct {
	store Store
}

// NewCommon создаёт API управления базой, пресетами и пользовательскими наборами.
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

// DeletePreset удаляет пресет. Пользовательские наборы от него не зависят.
func (c *Common) DeletePreset(ctx context.Context, id int) error {
	if err := c.store.DeletePreset(ctx, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("preset %d: %w", id, ErrNotFound)
		}
		return fmt.Errorf("delete preset %d: %w", id, err)
	}
	return nil
}

// GetUserSet возвращает пользовательский набор по идентификатору.
func (c *Common) GetUserSet(ctx context.Context, id int) (*UserSet, error) {
	set, err := c.store.GetUserSet(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("user set %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get user set %d: %w", id, err)
	}
	return set, nil
}

// ListUserSets возвращает пользовательские наборы пользователя.
func (c *Common) ListUserSets(ctx context.Context, userID int) ([]UserSet, error) {
	if userID <= 0 {
		return nil, ErrUserRequired
	}
	sets, err := c.store.ListUserSets(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list user sets %d: %w", userID, err)
	}
	return sets, nil
}

// ApplyPresetToSet заменяет значения существующего пользовательского набора значениями пресета.
func (c *Common) ApplyPresetToSet(ctx context.Context, presetID, setID int) error {
	preset, err := c.getPreset(ctx, presetID)
	if err != nil {
		return err
	}
	if setID <= 0 {
		return fmt.Errorf("user set %d: %w", setID, ErrNotFound)
	}
	set, err := c.store.GetUserSet(ctx, setID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("user set %d: %w", setID, ErrNotFound)
		}
		return fmt.Errorf("get user set %d: %w", setID, err)
	}
	return c.replaceSetValues(ctx, set, cloneValues(preset.Values))
}

// ApplyPresetToDefault заменяет значения default-набора пользователя значениями пресета.
func (c *Common) ApplyPresetToDefault(ctx context.Context, userID, presetID int) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	preset, err := c.getPreset(ctx, presetID)
	if err != nil {
		return err
	}
	set, err := c.store.FindUserDefaultSet(ctx, userID)
	if err != nil {
		return fmt.Errorf("find default user set %d: %w", userID, err)
	}
	if set == nil {
		if len(preset.Values) == 0 {
			return nil
		}
		set, err = c.store.EnsureUserDefaultSet(ctx, userID)
		if err != nil {
			return fmt.Errorf("ensure default user set %d: %w", userID, err)
		}
	}
	return c.replaceSetValues(ctx, set, cloneValues(preset.Values))
}

// CreateUserSetFromPreset создаёт новый пользовательский набор со значениями пресета.
func (c *Common) CreateUserSetFromPreset(
	ctx context.Context,
	userID int,
	name string,
	presetID int,
) (*UserSet, error) {
	if userID <= 0 {
		return nil, ErrUserRequired
	}
	if name == "" {
		return nil, ErrInvalidUserSet
	}
	preset, err := c.getPreset(ctx, presetID)
	if err != nil {
		return nil, err
	}
	set, err := c.store.CreateUserSet(ctx, userID, name, cloneValues(preset.Values))
	if err != nil {
		if errors.Is(err, ErrUserSetExists) {
			return nil, fmt.Errorf("user set %q: %w", name, ErrUserSetExists)
		}
		return nil, fmt.Errorf("create user set %q: %w", name, err)
	}
	return set, nil
}

// replaceSetValues заменяет значения набора; пустой default-набор удаляется.
func (c *Common) replaceSetValues(ctx context.Context, set *UserSet, values Values) error {
	if len(values) == 0 && set.Name == DefaultUserSetName {
		if err := c.store.DeleteUserSet(ctx, set.ID); err != nil && !errors.Is(err, ErrNotFound) {
			return fmt.Errorf("delete default user set %d: %w", set.ID, err)
		}
		return nil
	}
	set.Values = values
	if err := c.store.UpdateUserSet(ctx, *set); err != nil {
		if errors.Is(err, ErrNotFound) {
			return fmt.Errorf("user set %d: %w", set.ID, ErrNotFound)
		}
		return fmt.Errorf("update user set %d: %w", set.ID, err)
	}
	return nil
}

// getPreset загружает пресет и нормализует ошибку отсутствия.
func (c *Common) getPreset(ctx context.Context, id int) (*Preset, error) {
	preset, err := c.store.GetPreset(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, fmt.Errorf("preset %d: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get preset %d: %w", id, err)
	}
	return preset, nil
}
