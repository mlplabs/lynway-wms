package workconfig

import "context"

// Store — контракт хранения для workconfig. Методы Find* возвращают
// (nil, nil), если рабочее место не найдено.
type Store interface {
	GetBase(ctx context.Context) (Values, error)
	SetBase(ctx context.Context, values Values) error

	GetPreset(ctx context.Context, id int) (*Preset, error)
	ListPresets(ctx context.Context) ([]Preset, error)
	CreatePreset(ctx context.Context, name string, values Values) (*Preset, error)
	UpdatePreset(ctx context.Context, id int, name string, values Values) error
	DeletePreset(ctx context.Context, id int) error

	GetWorkplace(ctx context.Context, id int) (*Workplace, error)
	FindUserDefaultWorkplace(ctx context.Context, userID int) (*Workplace, error)
	FindZoneWorkplace(ctx context.Context, zoneID int) (*Workplace, error)
	EnsureUserDefaultWorkplace(ctx context.Context, userID int) (*Workplace, error)
	EnsureZoneWorkplace(ctx context.Context, zoneID int) (*Workplace, error)
	UpdateWorkplace(ctx context.Context, workplace Workplace) error
	DeleteWorkplace(ctx context.Context, id int) error
}
