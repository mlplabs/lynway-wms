package workconfig

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
)

// Key идентифицирует настройку. Ключи строковые, чтобы владелец функции
// мог держать свои константы рядом с ней.
type Key string

// Patch содержит только изменяемые настройки.
// Отсутствие ключа означает «оставить унаследованное / удалить переопределение».
// Явный nil сохраняется как JSON null и означает «авто / нет».
type Patch map[Key]any

// Values — разреженный набор настроек одного слоя наследования.
// Наличие ключа образует маску переопределений; явный null отличается
// от отсутствующего ключа.
type Values map[Key]json.RawMessage

// Subject — всё, что известно вызывающему коду о текущем контексте.
// Он намеренно не содержит идентификаторов пресетов и рабочих мест.
type Subject struct {
	UserID int
	ZoneID *int
}

// Layer определяет, из какого слоя пришло эффективное значение.
type Layer string

const (
	LayerBase      Layer = "base"
	LayerPreset    Layer = "preset"
	LayerWorkplace Layer = "workplace"
	LayerUnknown   Layer = ""
)

// Source предназначен только для интерфейса управления общей конфигурацией.
// Обычный код должен использовать эффективное значение, не интересуясь его источником.
type Source struct {
	Layer       Layer
	PresetID    *int
	WorkplaceID *int
}

// Snapshot — уже разрешённая цепочка наследования настроек.
type Snapshot struct {
	values  map[Key]json.RawMessage
	sources map[Key]Source
}

// newSnapshot создаёт пустой разрешённый снимок настроек.
func newSnapshot() Snapshot {
	return Snapshot{
		values:  make(map[Key]json.RawMessage),
		sources: make(map[Key]Source),
	}
}

// apply накладывает значения слоя поверх уже разрешённых и запоминает источник.
func (s *Snapshot) apply(values Values, source Source) {
	for key, raw := range values {
		if len(raw) == 0 {
			continue
		}
		s.values[key] = cloneRaw(raw)
		s.sources[key] = source
	}
}

// Has сообщает, присутствует ли ключ в разрешённых настройках.
func (s Snapshot) Has(key Key) bool {
	_, ok := s.values[key]
	return ok
}

// Raw возвращает сырое JSON-значение и признак наличия ключа.
// Явный null считается присутствующим значением.
func (s Snapshot) Raw(key Key) (json.RawMessage, bool) {
	raw, ok := s.values[key]
	if !ok {
		return nil, false
	}
	return cloneRaw(raw), true
}

// Get декодирует значение ключа в dst; для отсутствующего ключа возвращает false, nil.
func (s Snapshot) Get(key Key, dst any) (bool, error) {
	raw, ok := s.values[key]
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return true, fmt.Errorf("decode setting %q: %w", key, err)
	}
	return true, nil
}

// Source возвращает слой, из которого пришло эффективное значение ключа.
func (s Snapshot) Source(key Key) Source {
	if source, ok := s.sources[key]; ok {
		return source
	}
	return Source{Layer: LayerUnknown}
}

// Keys возвращает список ключей, присутствующих в разрешённых настройках.
func (s Snapshot) Keys() []Key {
	res := make([]Key, 0, len(s.values))
	for key := range s.values {
		res = append(res, key)
	}
	return res
}

// Values возвращает копию всех эффективных JSON-значений.
func (s Snapshot) Values() Values {
	res := make(Values, len(s.values))
	for key, raw := range s.values {
		res[key] = cloneRaw(raw)
	}
	return res
}

// Preset — переиспользуемый разреженный слой настроек. У пресетов нет родителя:
// поддерживается только цепочка база -> пресет -> рабочее место.
type Preset struct {
	ID     int
	Name   string
	Values Values
}

// Workplace — неявное рабочее место пользователя по умолчанию или явный контекст зоны.
// Может быть задан только один из UserID и ZoneID.
type Workplace struct {
	ID       int
	UserID   *int
	ZoneID   *int
	PresetID *int
	Values   Values
}

var (
	ErrNotFound         = errors.New("workconfig: not found")
	ErrUserRequired     = errors.New("workconfig: user id is required")
	ErrInvalidWorkplace = errors.New("workconfig: invalid workplace scope")
	ErrInvalidPreset    = errors.New("workconfig: preset name is required")
)

// cloneRaw создаёт независимую копию сырого JSON-значения.
func cloneRaw(raw json.RawMessage) json.RawMessage {
	if raw == nil {
		return nil
	}
	res := make(json.RawMessage, len(raw))
	copy(res, raw)
	return res
}

// cloneValues создаёт независимую копию разреженного набора значений.
func cloneValues(values Values) Values {
	res := make(Values, len(values))
	for key, raw := range values {
		res[key] = cloneRaw(raw)
	}
	return res
}

// encodePatch кодирует патч в разреженный набор JSON-значений; nil сохраняется как явный null.
func encodePatch(patch Patch) (Values, error) {
	res := make(Values, len(patch))
	for key, value := range patch {
		if key == "" {
			return nil, errors.New("workconfig: setting key is empty")
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("encode setting %q: %w", key, err)
		}
		res[key] = raw
	}
	return res, nil
}

// mergeValues накладывает значения src на dst поверх существующих ключей.
func mergeValues(dst, src Values) {
	for key, raw := range src {
		dst[key] = cloneRaw(raw)
	}
}

// equalJSON сравнивает JSON-значения семантически, независимо от форматирования и типа чисел.
func equalJSON(a, b json.RawMessage) bool {
	va, errA := decodeJSONValue(a)
	vb, errB := decodeJSONValue(b)
	if errA != nil || errB != nil {
		return bytes.Equal(bytes.TrimSpace(a), bytes.TrimSpace(b))
	}
	return reflect.DeepEqual(va, vb)
}

// decodeJSONValue декодирует сырой JSON в произвольное значение с сохранением точности чисел.
func decodeJSONValue(raw json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

// intPtr возвращает указатель на переданное целое число.
func intPtr(v int) *int {
	return &v
}
