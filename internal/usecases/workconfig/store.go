package workconfig

import "context"

// Store — контракт хранения для workconfig. Методы Find* возвращают
// (nil, nil), если запись не найдена.
type Store interface {
	GetBase(ctx context.Context) (Values, error)
	SetBase(ctx context.Context, values Values) error

	GetPreset(ctx context.Context, id int) (*Preset, error)
	ListPresets(ctx context.Context) ([]Preset, error)
	CreatePreset(ctx context.Context, name string, values Values) (*Preset, error)
	UpdatePreset(ctx context.Context, id int, name string, values Values) error
	DeletePreset(ctx context.Context, id int) error

	GetUserSet(ctx context.Context, id int) (*UserSet, error)
	ListUserSets(ctx context.Context, userID int) ([]UserSet, error)
	FindUserDefaultSet(ctx context.Context, userID int) (*UserSet, error)
	CreateUserSet(ctx context.Context, userID int, name string, values Values) (*UserSet, error)
	EnsureUserDefaultSet(ctx context.Context, userID int) (*UserSet, error)
	UpdateUserSet(ctx context.Context, set UserSet) error
	DeleteUserSet(ctx context.Context, id int) error
}
