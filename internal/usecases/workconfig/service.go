package workconfig

import (
	"context"
	"fmt"
)

// Service разрешает настройки по цепочке база -> пользовательский набор
// и записывает переопределения в default-набор пользователя.
type Service struct {
	store Store
}

// NewService создаёт сервис разрешения и изменения настроек поверх хранилища.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Resolve вычисляет эффективные настройки пользователя по его default-набору
// и ничего не создаёт.
func (s *Service) Resolve(ctx context.Context, subject Subject) (Snapshot, error) {
	if subject.UserID <= 0 {
		return s.resolveSet(ctx, nil)
	}
	set, err := s.store.FindUserDefaultSet(ctx, subject.UserID)
	if err != nil {
		return Snapshot{}, fmt.Errorf("find default user set %d: %w", subject.UserID, err)
	}
	return s.resolveSet(ctx, set)
}

// ResolveSet вычисляет эффективные настройки конкретного пользовательского набора.
func (s *Service) ResolveSet(ctx context.Context, setID int) (Snapshot, error) {
	if setID <= 0 {
		return Snapshot{}, fmt.Errorf("user set %d: %w", setID, ErrNotFound)
	}
	set, err := s.store.GetUserSet(ctx, setID)
	if err != nil {
		return Snapshot{}, fmt.Errorf("get user set %d: %w", setID, err)
	}
	return s.resolveSet(ctx, set)
}

// resolveSet вычисляет base -> user set; nil означает только базовый слой.
func (s *Service) resolveSet(ctx context.Context, set *UserSet) (Snapshot, error) {
	base, err := s.store.GetBase(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("get base settings: %w", err)
	}

	snapshot := newSnapshot()
	snapshot.apply(base, Source{Layer: LayerBase})
	if set == nil {
		return snapshot, nil
	}

	setID := set.ID
	snapshot.apply(set.Values, Source{Layer: LayerUser, UserSetID: &setID})
	return snapshot, nil
}

// OwnValues возвращает собственные переопределения default-набора пользователя
// без разрешения наследования. Для отсутствующего набора возвращается пустой набор.
func (s *Service) OwnValues(ctx context.Context, subject Subject) (Values, error) {
	if subject.UserID <= 0 {
		return Values{}, nil
	}
	set, err := s.store.FindUserDefaultSet(ctx, subject.UserID)
	if err != nil {
		return nil, fmt.Errorf("find default user set %d: %w", subject.UserID, err)
	}
	if set == nil {
		return Values{}, nil
	}
	return cloneValues(set.Values), nil
}

// SetDefault изменяет переопределения в default-наборе пользователя.
func (s *Service) SetDefault(ctx context.Context, userID int, patch Patch) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	patchValues, err := encodePatch(patch)
	if err != nil {
		return err
	}
	if len(patchValues) == 0 {
		return nil
	}

	set, err := s.store.FindUserDefaultSet(ctx, userID)
	if err != nil {
		return fmt.Errorf("find default user set %d: %w", userID, err)
	}

	base, err := s.store.GetBase(ctx)
	if err != nil {
		return fmt.Errorf("get base settings: %w", err)
	}

	values := Values{}
	if set != nil {
		values = cloneValues(set.Values)
	}
	for key, raw := range patchValues {
		if baseRaw, ok := base[key]; ok && equalJSON(baseRaw, raw) {
			delete(values, key)
			continue
		}
		values[key] = raw
	}

	if len(values) == 0 {
		if set != nil {
			return s.store.DeleteUserSet(ctx, set.ID)
		}
		return nil
	}

	if set == nil {
		set, err = s.store.EnsureUserDefaultSet(ctx, userID)
		if err != nil {
			return fmt.Errorf("ensure default user set %d: %w", userID, err)
		}
		// Параллельный запрос мог уже создать переопределения; объединяем их.
		for key, raw := range set.Values {
			if _, exists := values[key]; !exists {
				values[key] = raw
			}
		}
	}

	set.Values = values
	if err := s.store.UpdateUserSet(ctx, *set); err != nil {
		return fmt.Errorf("update user set %d: %w", set.ID, err)
	}
	return nil
}

// ResetDefault удаляет указанные ключи (или все, если ключи не переданы)
// из default-набора пользователя и удаляет опустевший набор.
func (s *Service) ResetDefault(ctx context.Context, userID int, keys ...Key) error {
	if userID <= 0 {
		return ErrUserRequired
	}
	set, err := s.store.FindUserDefaultSet(ctx, userID)
	if err != nil {
		return fmt.Errorf("find default user set %d: %w", userID, err)
	}
	if set == nil {
		return nil
	}
	if len(set.Values) == 0 {
		return nil
	}

	values := cloneValues(set.Values)
	if len(keys) == 0 {
		values = Values{}
	} else {
		for _, key := range keys {
			delete(values, key)
		}
	}

	if len(values) == 0 {
		return s.store.DeleteUserSet(ctx, set.ID)
	}
	set.Values = values
	if err := s.store.UpdateUserSet(ctx, *set); err != nil {
		return fmt.Errorf("update user set %d: %w", set.ID, err)
	}
	return nil
}
