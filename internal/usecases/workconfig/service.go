package workconfig

import (
	"context"
	"fmt"
)

// Service разрешает настройки по единственной цепочке
// база -> пресет -> рабочее место и записывает обычные переопределения,
// не раскрывая вызывающему коду пресеты и рабочие места.
type Service struct {
	store Store
}

// NewService создаёт сервис разрешения и изменения настроек поверх хранилища.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Resolve вычисляет эффективные настройки по цепочке база → пресет → рабочее место и ничего не создаёт.
func (s *Service) Resolve(ctx context.Context, subject Subject) (Snapshot, error) {
	base, err := s.store.GetBase(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("get base settings: %w", err)
	}

	snapshot := newSnapshot()
	snapshot.apply(base, Source{Layer: LayerBase})

	workplace, err := s.findWorkplace(ctx, subject)
	if err != nil {
		return Snapshot{}, err
	}
	if workplace == nil {
		return snapshot, nil
	}

	if workplace.PresetID != nil {
		preset, err := s.store.GetPreset(ctx, *workplace.PresetID)
		if err != nil {
			return Snapshot{}, fmt.Errorf("get preset %d: %w", *workplace.PresetID, err)
		}
		presetID := preset.ID
		snapshot.apply(preset.Values, Source{Layer: LayerPreset, PresetID: &presetID})
	}

	workplaceID := workplace.ID
	snapshot.apply(workplace.Values, Source{Layer: LayerWorkplace, WorkplaceID: &workplaceID})

	return snapshot, nil
}

// SetDefault изменяет переопределения в неявном рабочем месте пользователя по умолчанию.
func (s *Service) SetDefault(ctx context.Context, userID int, patch Patch) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	return s.setHere(ctx, Subject{UserID: userID}, patch)
}

// ResetDefault удаляет переопределения из неявного рабочего места пользователя по умолчанию.
func (s *Service) ResetDefault(ctx context.Context, userID int, keys ...Key) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	return s.resetHere(ctx, Subject{UserID: userID}, keys...)
}

// SetHere изменяет настройки текущего контекста: рабочего места зоны,
// если задана ZoneID, иначе рабочего места пользователя по умолчанию.
func (s *Service) SetHere(ctx context.Context, subject Subject, patch Patch) error {
	return s.setHere(ctx, subject, patch)
}

// ResetHere удаляет переопределения из рабочего места текущего контекста.
func (s *Service) ResetHere(ctx context.Context, subject Subject, keys ...Key) error {
	return s.resetHere(ctx, subject, keys...)
}

// setHere применяет патч к точному контексту, при необходимости создаёт неявное
// рабочее место и убирает переопределения, совпадающие с унаследованными.
func (s *Service) setHere(ctx context.Context, subject Subject, patch Patch) error {
	patchValues, err := encodePatch(patch)
	if err != nil {
		return err
	}
	if len(patchValues) == 0 {
		return nil
	}

	workplace, err := s.findContextWorkplace(ctx, subject)
	if err != nil {
		return err
	}

	inherited, err := s.inheritedValues(ctx, workplace)
	if err != nil {
		return err
	}

	values := Values{}
	if workplace != nil {
		values = cloneValues(workplace.Values)
	}
	for key, raw := range patchValues {
		if parentRaw, ok := inherited[key]; ok && equalJSON(parentRaw, raw) {
			delete(values, key)
			continue
		}
		values[key] = raw
	}

	if len(values) == 0 {
		if workplace != nil && workplace.PresetID == nil {
			return s.store.DeleteWorkplace(ctx, workplace.ID)
		}
		if workplace != nil {
			workplace.Values = values
			return s.store.UpdateWorkplace(ctx, *workplace)
		}
		return nil
	}

	if workplace == nil {
		workplace, err = s.ensureWorkplace(ctx, subject)
		if err != nil {
			return err
		}
		// Параллельный запрос мог уже создать переопределения; объединяем их.
		for key, raw := range workplace.Values {
			if _, exists := values[key]; !exists {
				values[key] = raw
			}
		}
	}

	workplace.Values = values
	return s.store.UpdateWorkplace(ctx, *workplace)
}

// resetHere удаляет указанные ключи (или все, если ключи не переданы)
// и удаляет опустевшее рабочее место без пресета.
func (s *Service) resetHere(ctx context.Context, subject Subject, keys ...Key) error {
	workplace, err := s.findContextWorkplace(ctx, subject)
	if err != nil {
		return err
	}
	if workplace == nil {
		return nil
	}
	if len(workplace.Values) == 0 {
		return nil
	}

	values := cloneValues(workplace.Values)
	if len(keys) == 0 {
		values = Values{}
	} else {
		for _, key := range keys {
			delete(values, key)
		}
	}

	if len(values) == 0 && workplace.PresetID == nil {
		return s.store.DeleteWorkplace(ctx, workplace.ID)
	}
	workplace.Values = values
	return s.store.UpdateWorkplace(ctx, *workplace)
}

// findWorkplace ищет рабочее место для чтения: рабочее место зоны,
// а при его отсутствии — неявное рабочее место пользователя.
func (s *Service) findWorkplace(ctx context.Context, subject Subject) (*Workplace, error) {
	if subject.ZoneID != nil {
		workplace, err := s.store.FindZoneWorkplace(ctx, *subject.ZoneID)
		if err != nil {
			return nil, fmt.Errorf("find zone workplace %d: %w", *subject.ZoneID, err)
		}
		if workplace != nil {
			return workplace, nil
		}
	}
	if subject.UserID > 0 {
		workplace, err := s.store.FindUserDefaultWorkplace(ctx, subject.UserID)
		if err != nil {
			return nil, fmt.Errorf("find user workplace %d: %w", subject.UserID, err)
		}
		return workplace, nil
	}
	return nil, nil
}

// findContextWorkplace ищет рабочее место только для точного контекста
// без подмены зоны пользовательским рабочим местом.
func (s *Service) findContextWorkplace(ctx context.Context, subject Subject) (*Workplace, error) {
	if subject.ZoneID != nil {
		workplace, err := s.store.FindZoneWorkplace(ctx, *subject.ZoneID)
		if err != nil {
			return nil, fmt.Errorf("find zone workplace %d: %w", *subject.ZoneID, err)
		}
		return workplace, nil
	}
	if subject.UserID > 0 {
		workplace, err := s.store.FindUserDefaultWorkplace(ctx, subject.UserID)
		if err != nil {
			return nil, fmt.Errorf("find user workplace %d: %w", subject.UserID, err)
		}
		return workplace, nil
	}
	return nil, nil
}

// ensureWorkplace возвращает существующее или создаёт неявное рабочее место для контекста.
func (s *Service) ensureWorkplace(ctx context.Context, subject Subject) (*Workplace, error) {
	if subject.ZoneID != nil {
		workplace, err := s.store.EnsureZoneWorkplace(ctx, *subject.ZoneID)
		if err != nil {
			return nil, fmt.Errorf("ensure zone workplace %d: %w", *subject.ZoneID, err)
		}
		return workplace, nil
	}
	if subject.UserID > 0 {
		workplace, err := s.store.EnsureUserDefaultWorkplace(ctx, subject.UserID)
		if err != nil {
			return nil, fmt.Errorf("ensure user workplace %d: %w", subject.UserID, err)
		}
		return workplace, nil
	}
	return nil, ErrUserRequired
}

// inheritedValues возвращает значения, унаследованные рабочим местом от базы и пресета,
// без его собственных переопределений.
func (s *Service) inheritedValues(ctx context.Context, workplace *Workplace) (Values, error) {
	base, err := s.store.GetBase(ctx)
	if err != nil {
		return nil, fmt.Errorf("get base settings: %w", err)
	}
	res := cloneValues(base)
	if workplace == nil || workplace.PresetID == nil {
		return res, nil
	}
	preset, err := s.store.GetPreset(ctx, *workplace.PresetID)
	if err != nil {
		return nil, fmt.Errorf("get preset %d: %w", *workplace.PresetID, err)
	}
	mergeValues(res, preset.Values)
	return res, nil
}
