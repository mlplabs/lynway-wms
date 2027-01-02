package workconfig

import (
	"context"
	"sync"
)

// MemoryStore — реализация Store в памяти. Полезна для тестов
// и работы без базы данных; в production используется PostgreSQL-хранилище.
type MemoryStore struct {
	mu         sync.RWMutex
	base       Values
	presets    map[int]Preset
	userSets   map[int]UserSet
	nextPreset int
	nextSet    int
}

// NewMemoryStore создаёт пустое хранилище настроек в памяти.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		base:       Values{},
		presets:    make(map[int]Preset),
		userSets:   make(map[int]UserSet),
		nextPreset: 1,
		nextSet:    1,
	}
}

// GetBase возвращает копию базовых настроек.
func (m *MemoryStore) GetBase(context.Context) (Values, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return cloneValues(m.base), nil
}

// SetBase заменяет базовые настройки переданными значениями.
func (m *MemoryStore) SetBase(_ context.Context, values Values) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.base = cloneValues(values)
	return nil
}

// GetPreset возвращает копию пресета по идентификатору или ErrNotFound.
func (m *MemoryStore) GetPreset(_ context.Context, id int) (*Preset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	preset, ok := m.presets[id]
	if !ok {
		return nil, ErrNotFound
	}
	preset.Values = cloneValues(preset.Values)
	return &preset, nil
}

// ListPresets возвращает пресеты в порядке возрастания идентификаторов.
func (m *MemoryStore) ListPresets(context.Context) ([]Preset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]Preset, 0, len(m.presets))
	for id := 1; id < m.nextPreset; id++ {
		if preset, ok := m.presets[id]; ok {
			preset.Values = cloneValues(preset.Values)
			res = append(res, preset)
		}
	}
	return res, nil
}

// CreatePreset создаёт новый пресет и возвращает его копию.
func (m *MemoryStore) CreatePreset(_ context.Context, name string, values Values) (*Preset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	preset := Preset{
		ID:     m.nextPreset,
		Name:   name,
		Values: cloneValues(values),
	}
	m.nextPreset++
	m.presets[preset.ID] = preset
	copyPreset := preset
	copyPreset.Values = cloneValues(preset.Values)
	return &copyPreset, nil
}

// UpdatePreset заменяет имя и значения существующего пресета.
func (m *MemoryStore) UpdatePreset(_ context.Context, id int, name string, values Values) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.presets[id]; !ok {
		return ErrNotFound
	}
	m.presets[id] = Preset{ID: id, Name: name, Values: cloneValues(values)}
	return nil
}

// DeletePreset удаляет пресет. Пользовательские наборы от него не зависят.
func (m *MemoryStore) DeletePreset(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.presets[id]; !ok {
		return ErrNotFound
	}
	delete(m.presets, id)
	return nil
}

// GetUserSet возвращает копию пользовательского набора по идентификатору или ErrNotFound.
func (m *MemoryStore) GetUserSet(_ context.Context, id int) (*UserSet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	set, ok := m.userSets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneUserSet(set), nil
}

// ListUserSets возвращает наборы пользователя в порядке возрастания идентификаторов.
func (m *MemoryStore) ListUserSets(_ context.Context, userID int) ([]UserSet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]UserSet, 0)
	for id := 1; id < m.nextSet; id++ {
		if set, ok := m.userSets[id]; ok && set.UserID == userID {
			res = append(res, *cloneUserSet(set))
		}
	}
	return res, nil
}

// FindUserDefaultSet ищет default-набор пользователя; при отсутствии возвращает nil, nil.
func (m *MemoryStore) FindUserDefaultSet(_ context.Context, userID int) (*UserSet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, set := range m.userSets {
		if set.UserID == userID && set.Name == DefaultUserSetName {
			return cloneUserSet(set), nil
		}
	}
	return nil, nil
}

// CreateUserSet создаёт набор пользователя с уникальным для пользователя именем.
func (m *MemoryStore) CreateUserSet(_ context.Context, userID int, name string, values Values) (*UserSet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, set := range m.userSets {
		if set.UserID == userID && set.Name == name {
			return nil, ErrUserSetExists
		}
	}
	set := UserSet{
		ID:     m.nextSet,
		UserID: userID,
		Name:   name,
		Values: cloneValues(values),
	}
	m.nextSet++
	m.userSets[set.ID] = set
	return cloneUserSet(set), nil
}

// EnsureUserDefaultSet возвращает default-набор пользователя, создавая его при отсутствии.
func (m *MemoryStore) EnsureUserDefaultSet(_ context.Context, userID int) (*UserSet, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, set := range m.userSets {
		if set.UserID == userID && set.Name == DefaultUserSetName {
			return cloneUserSet(set), nil
		}
	}
	set := UserSet{
		ID:     m.nextSet,
		UserID: userID,
		Name:   DefaultUserSetName,
		Values: Values{},
	}
	m.nextSet++
	m.userSets[set.ID] = set
	return cloneUserSet(set), nil
}

// UpdateUserSet сохраняет изменённый пользовательский набор по идентификатору.
func (m *MemoryStore) UpdateUserSet(_ context.Context, set UserSet) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.userSets[set.ID]
	if !ok {
		return ErrNotFound
	}
	for id, other := range m.userSets {
		if id != set.ID && other.UserID == set.UserID && other.Name == set.Name {
			return ErrUserSetExists
		}
	}
	if existing.UserID != set.UserID {
		return ErrNotFound
	}
	m.userSets[set.ID] = *cloneUserSet(set)
	return nil
}

// DeleteUserSet удаляет пользовательский набор по идентификатору.
func (m *MemoryStore) DeleteUserSet(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.userSets[id]; !ok {
		return ErrNotFound
	}
	delete(m.userSets, id)
	return nil
}

// userSetCount возвращает текущее количество пользовательских наборов (для тестов).
func (m *MemoryStore) userSetCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.userSets)
}

// cloneUserSet создаёт глубокую копию пользовательского набора.
func cloneUserSet(set UserSet) *UserSet {
	res := set
	res.Values = cloneValues(set.Values)
	return &res
}
