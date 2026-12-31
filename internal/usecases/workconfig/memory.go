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
	workplaces map[int]Workplace
	nextPreset int
	nextWp     int
}

// NewMemoryStore создаёт пустое хранилище настроек в памяти.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		base:       Values{},
		presets:    make(map[int]Preset),
		workplaces: make(map[int]Workplace),
		nextPreset: 1,
		nextWp:     1,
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

// DeletePreset удаляет пресет и снимает его привязку с рабочих мест.
func (m *MemoryStore) DeletePreset(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.presets[id]; !ok {
		return ErrNotFound
	}
	delete(m.presets, id)
	for wpID, wp := range m.workplaces {
		if wp.PresetID != nil && *wp.PresetID == id {
			wp.PresetID = nil
			if len(wp.Values) == 0 {
				delete(m.workplaces, wpID)
				continue
			}
			m.workplaces[wpID] = wp
		}
	}
	return nil
}

// GetWorkplace возвращает копию рабочего места по идентификатору или ErrNotFound.
func (m *MemoryStore) GetWorkplace(_ context.Context, id int) (*Workplace, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	wp, ok := m.workplaces[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneWorkplace(wp), nil
}

// FindUserDefaultWorkplace ищет неявное рабочее место пользователя по UserID.
func (m *MemoryStore) FindUserDefaultWorkplace(_ context.Context, userID int) (*Workplace, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, wp := range m.workplaces {
		if wp.UserID != nil && *wp.UserID == userID && wp.ZoneID == nil {
			return cloneWorkplace(wp), nil
		}
	}
	return nil, nil
}

// FindZoneWorkplace ищет рабочее место контекста зоны по ZoneID.
func (m *MemoryStore) FindZoneWorkplace(_ context.Context, zoneID int) (*Workplace, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, wp := range m.workplaces {
		if wp.ZoneID != nil && *wp.ZoneID == zoneID {
			return cloneWorkplace(wp), nil
		}
	}
	return nil, nil
}

// EnsureUserDefaultWorkplace возвращает неявное рабочее место пользователя, создавая его при отсутствии.
func (m *MemoryStore) EnsureUserDefaultWorkplace(_ context.Context, userID int) (*Workplace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, wp := range m.workplaces {
		if wp.UserID != nil && *wp.UserID == userID && wp.ZoneID == nil {
			return cloneWorkplace(wp), nil
		}
	}
	wp := Workplace{ID: m.nextWp, UserID: intPtr(userID), Values: Values{}}
	m.nextWp++
	m.workplaces[wp.ID] = wp
	return cloneWorkplace(wp), nil
}

// EnsureZoneWorkplace возвращает рабочее место зоны, создавая его при отсутствии.
func (m *MemoryStore) EnsureZoneWorkplace(_ context.Context, zoneID int) (*Workplace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, wp := range m.workplaces {
		if wp.ZoneID != nil && *wp.ZoneID == zoneID {
			return cloneWorkplace(wp), nil
		}
	}
	wp := Workplace{ID: m.nextWp, ZoneID: intPtr(zoneID), Values: Values{}}
	m.nextWp++
	m.workplaces[wp.ID] = wp
	return cloneWorkplace(wp), nil
}

// UpdateWorkplace сохраняет изменённое рабочее место по идентификатору.
func (m *MemoryStore) UpdateWorkplace(_ context.Context, workplace Workplace) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.workplaces[workplace.ID]; !ok {
		return ErrNotFound
	}
	m.workplaces[workplace.ID] = *cloneWorkplace(workplace)
	return nil
}

// DeleteWorkplace удаляет рабочее место по идентификатору.
func (m *MemoryStore) DeleteWorkplace(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.workplaces[id]; !ok {
		return ErrNotFound
	}
	delete(m.workplaces, id)
	return nil
}

// workplaceCount возвращает текущее количество рабочих мест (для тестов).
func (m *MemoryStore) workplaceCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.workplaces)
}

// cloneWorkplace создаёт глубокую копию рабочего места.
func cloneWorkplace(wp Workplace) *Workplace {
	res := wp
	if wp.UserID != nil {
		res.UserID = intPtr(*wp.UserID)
	}
	if wp.ZoneID != nil {
		res.ZoneID = intPtr(*wp.ZoneID)
	}
	if wp.PresetID != nil {
		res.PresetID = intPtr(*wp.PresetID)
	}
	res.Values = cloneValues(wp.Values)
	return &res
}
