package printtemplate

import (
	"context"
	"sync"
	"time"
)

// MemoryStore — хранилище каталога шаблонов в памяти для тестов.
type MemoryStore struct {
	mu        sync.RWMutex
	templates map[int]Template
	nextID    int
}

// NewMemoryStore создаёт пустое хранилище шаблонов в памяти.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		templates: make(map[int]Template),
		nextID:    1,
	}
}

// List возвращает копии шаблонов в порядке возрастания идентификаторов.
func (m *MemoryStore) List(context.Context) ([]Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	res := make([]Template, 0, len(m.templates))
	for id := 1; id < m.nextID; id++ {
		if tpl, ok := m.templates[id]; ok {
			res = append(res, *cloneTemplate(tpl))
		}
	}
	return res, nil
}

// Get возвращает копию шаблона по идентификатору или ErrNotFound.
func (m *MemoryStore) Get(_ context.Context, id int) (*Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tpl, ok := m.templates[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneTemplate(tpl), nil
}

// Create сохраняет новый шаблон и присваивает идентификатор и временные метки.
func (m *MemoryStore) Create(_ context.Context, tpl *Template) (*Template, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now().UTC()
	saved := *cloneTemplate(*tpl)
	saved.ID = m.nextID
	saved.CreatedAt = now
	saved.UpdatedAt = now
	m.nextID++
	m.templates[saved.ID] = saved
	return cloneTemplate(saved), nil
}

// Update перезаписывает текущее состояние шаблона, сохраняя автора и время создания.
func (m *MemoryStore) Update(_ context.Context, tpl *Template) (*Template, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.templates[tpl.ID]
	if !ok {
		return nil, ErrNotFound
	}
	existing.Name = tpl.Name
	existing.PrintType = tpl.PrintType
	existing.Body = cloneBody(tpl.Body)
	existing.Media = tpl.Media
	existing.UpdatedBy = cloneIntPtr(tpl.UpdatedBy)
	existing.UpdatedAt = time.Now().UTC()
	m.templates[tpl.ID] = existing
	return cloneTemplate(existing), nil
}

// Delete удаляет шаблон по идентификатору.
func (m *MemoryStore) Delete(_ context.Context, id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.templates[id]; !ok {
		return ErrNotFound
	}
	delete(m.templates, id)
	return nil
}

// cloneTemplate создаёт глубокую копию шаблона.
func cloneTemplate(tpl Template) *Template {
	res := tpl
	res.Body = cloneBody(tpl.Body)
	res.CreatedBy = cloneIntPtr(tpl.CreatedBy)
	res.UpdatedBy = cloneIntPtr(tpl.UpdatedBy)
	return &res
}
