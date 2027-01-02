package workconfig

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lib/pq"
	ucworkconfig "github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

const userSetColumns = `id, user_id, name, values`

type pgStore struct {
	conn *sql.DB
}

// NewStore создаёт PostgreSQL-хранилище настроек ucworkconfig.
func NewStore(conn *sql.DB) *pgStore {
	return &pgStore{conn: conn}
}

// GetBase возвращает базовые настройки; при отсутствии строки возвращает пустой набор.
func (s *pgStore) GetBase(ctx context.Context) (ucworkconfig.Values, error) {
	var raw []byte
	err := s.conn.QueryRowContext(ctx, `SELECT values FROM workconfig_base WHERE id = 1`).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ucworkconfig.Values{}, nil
		}
		return nil, fmt.Errorf("get workconfig base: %w", err)
	}
	return decodeValues(raw)
}

// SetBase сохраняет базовые настройки в единственной строке таблицы.
func (s *pgStore) SetBase(ctx context.Context, values ucworkconfig.Values) error {
	raw, err := encodeValues(values)
	if err != nil {
		return err
	}
	_, err = s.conn.ExecContext(ctx, `
		INSERT INTO workconfig_base (id, values, updated_at)
		VALUES (1, $1::jsonb, NOW())
		ON CONFLICT (id) DO UPDATE
		SET values = EXCLUDED.values,
		    updated_at = NOW()`, raw)
	if err != nil {
		return fmt.Errorf("set workconfig base: %w", err)
	}
	return nil
}

// GetPreset возвращает пресет по идентификатору или ErrNotFound.
func (s *pgStore) GetPreset(ctx context.Context, id int) (*ucworkconfig.Preset, error) {
	row := s.conn.QueryRowContext(ctx, `SELECT id, name, values FROM workconfig_presets WHERE id = $1`, id)
	preset, err := scanPreset(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ucworkconfig.ErrNotFound
		}
		return nil, fmt.Errorf("get workconfig preset %d: %w", id, err)
	}
	return preset, nil
}

// ListPresets возвращает все пресеты в порядке возрастания идентификаторов.
func (s *pgStore) ListPresets(ctx context.Context) ([]ucworkconfig.Preset, error) {
	rows, err := s.conn.QueryContext(ctx, `SELECT id, name, values FROM workconfig_presets ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list workconfig presets: %w", err)
	}
	defer rows.Close()

	res := make([]ucworkconfig.Preset, 0)
	for rows.Next() {
		preset, err := scanPreset(rows)
		if err != nil {
			return nil, fmt.Errorf("scan workconfig preset: %w", err)
		}
		res = append(res, *preset)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workconfig presets: %w", err)
	}
	return res, nil
}

// CreatePreset создаёт пресет и возвращает его с присвоенным идентификатором.
func (s *pgStore) CreatePreset(ctx context.Context, name string, values ucworkconfig.Values) (*ucworkconfig.Preset, error) {
	raw, err := encodeValues(values)
	if err != nil {
		return nil, err
	}
	var id int
	if err := s.conn.QueryRowContext(ctx, `
		INSERT INTO workconfig_presets (name, values)
		VALUES ($1, $2::jsonb)
		RETURNING id`, name, raw).Scan(&id); err != nil {
		return nil, fmt.Errorf("create workconfig preset: %w", err)
	}
	return &ucworkconfig.Preset{ID: id, Name: name, Values: values}, nil
}

// UpdatePreset заменяет имя и значения пресета.
func (s *pgStore) UpdatePreset(ctx context.Context, id int, name string, values ucworkconfig.Values) error {
	raw, err := encodeValues(values)
	if err != nil {
		return err
	}
	res, err := s.conn.ExecContext(ctx, `
		UPDATE workconfig_presets
		SET name = $1,
		    values = $2::jsonb,
		    updated_at = NOW()
		WHERE id = $3`, name, raw, id)
	if err != nil {
		return fmt.Errorf("update workconfig preset %d: %w", id, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ucworkconfig.ErrNotFound
	}
	return nil
}

// DeletePreset удаляет пресет по идентификатору.
func (s *pgStore) DeletePreset(ctx context.Context, id int) error {
	res, err := s.conn.ExecContext(ctx, `DELETE FROM workconfig_presets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workconfig preset %d: %w", id, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ucworkconfig.ErrNotFound
	}
	return nil
}

// GetUserSet возвращает пользовательский набор по идентификатору или ErrNotFound.
func (s *pgStore) GetUserSet(ctx context.Context, id int) (*ucworkconfig.UserSet, error) {
	row := s.conn.QueryRowContext(ctx, `SELECT `+userSetColumns+` FROM workconfig_user_sets WHERE id = $1`, id)
	set, err := scanUserSet(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ucworkconfig.ErrNotFound
		}
		return nil, fmt.Errorf("get workconfig user set %d: %w", id, err)
	}
	return set, nil
}

// ListUserSets возвращает пользовательские наборы пользователя в порядке идентификаторов.
func (s *pgStore) ListUserSets(ctx context.Context, userID int) ([]ucworkconfig.UserSet, error) {
	rows, err := s.conn.QueryContext(ctx, `
		SELECT `+userSetColumns+`
		FROM workconfig_user_sets
		WHERE user_id = $1
		ORDER BY id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list workconfig user sets %d: %w", userID, err)
	}
	defer rows.Close()

	res := make([]ucworkconfig.UserSet, 0)
	for rows.Next() {
		set, err := scanUserSet(rows)
		if err != nil {
			return nil, fmt.Errorf("scan workconfig user set: %w", err)
		}
		res = append(res, *set)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workconfig user sets: %w", err)
	}
	return res, nil
}

// FindUserDefaultSet ищет default-набор пользователя; при отсутствии возвращает nil, nil.
func (s *pgStore) FindUserDefaultSet(ctx context.Context, userID int) (*ucworkconfig.UserSet, error) {
	row := s.conn.QueryRowContext(ctx, `
		SELECT `+userSetColumns+`
		FROM workconfig_user_sets
		WHERE user_id = $1 AND name = $2`, userID, ucworkconfig.DefaultUserSetName)
	set, err := scanUserSet(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find default workconfig user set %d: %w", userID, err)
	}
	return set, nil
}

// CreateUserSet создаёт пользовательский набор и возвращает его с идентификатором.
func (s *pgStore) CreateUserSet(
	ctx context.Context,
	userID int,
	name string,
	values ucworkconfig.Values,
) (*ucworkconfig.UserSet, error) {
	raw, err := encodeValues(values)
	if err != nil {
		return nil, err
	}
	row := s.conn.QueryRowContext(ctx, `
		INSERT INTO workconfig_user_sets (user_id, name, values)
		VALUES ($1, $2, $3::jsonb)
		RETURNING `+userSetColumns, userID, name, raw)
	set, err := scanUserSet(row)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ucworkconfig.ErrUserSetExists
		}
		return nil, fmt.Errorf("create workconfig user set: %w", err)
	}
	return set, nil
}

// EnsureUserDefaultSet возвращает или создаёт default-набор пользователя атомарно.
func (s *pgStore) EnsureUserDefaultSet(ctx context.Context, userID int) (*ucworkconfig.UserSet, error) {
	row := s.conn.QueryRowContext(ctx, `
		INSERT INTO workconfig_user_sets (user_id, name)
		VALUES ($1, $2)
		ON CONFLICT (user_id, name)
		DO UPDATE SET updated_at = workconfig_user_sets.updated_at
		RETURNING `+userSetColumns, userID, ucworkconfig.DefaultUserSetName)
	set, err := scanUserSet(row)
	if err != nil {
		return nil, fmt.Errorf("ensure default workconfig user set %d: %w", userID, err)
	}
	return set, nil
}

// UpdateUserSet сохраняет имя и значения пользовательского набора.
func (s *pgStore) UpdateUserSet(ctx context.Context, set ucworkconfig.UserSet) error {
	raw, err := encodeValues(set.Values)
	if err != nil {
		return err
	}
	res, err := s.conn.ExecContext(ctx, `
		UPDATE workconfig_user_sets
		SET name = $1,
		    values = $2::jsonb,
		    updated_at = NOW()
		WHERE id = $3 AND user_id = $4`, set.Name, raw, set.ID, set.UserID)
	if err != nil {
		if isUniqueViolation(err) {
			return ucworkconfig.ErrUserSetExists
		}
		return fmt.Errorf("update workconfig user set %d: %w", set.ID, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ucworkconfig.ErrNotFound
	}
	return nil
}

// DeleteUserSet удаляет пользовательский набор по идентификатору.
func (s *pgStore) DeleteUserSet(ctx context.Context, id int) error {
	res, err := s.conn.ExecContext(ctx, `DELETE FROM workconfig_user_sets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workconfig user set %d: %w", id, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ucworkconfig.ErrNotFound
	}
	return nil
}

// scanPreset читает строку пресета и декодирует JSONB-значения.
func scanPreset(scanner interface{ Scan(...any) error }) (*ucworkconfig.Preset, error) {
	var (
		preset ucworkconfig.Preset
		raw    []byte
	)
	if err := scanner.Scan(&preset.ID, &preset.Name, &raw); err != nil {
		return nil, err
	}
	values, err := decodeValues(raw)
	if err != nil {
		return nil, err
	}
	preset.Values = values
	return &preset, nil
}

// scanUserSet читает строку пользовательского набора и декодирует значения.
func scanUserSet(scanner interface{ Scan(...any) error }) (*ucworkconfig.UserSet, error) {
	var (
		set ucworkconfig.UserSet
		raw []byte
	)
	if err := scanner.Scan(&set.ID, &set.UserID, &set.Name, &raw); err != nil {
		return nil, err
	}
	values, err := decodeValues(raw)
	if err != nil {
		return nil, err
	}
	set.Values = values
	return &set, nil
}

// isUniqueViolation сообщает, что ошибка PostgreSQL вызвана нарушением уникальности.
func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

// encodeValues кодирует разреженный набор значений в JSON для записи в JSONB.
func encodeValues(values ucworkconfig.Values) (string, error) {
	if values == nil {
		values = ucworkconfig.Values{}
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "", fmt.Errorf("encode workconfig values: %w", err)
	}
	return string(raw), nil
}

// decodeValues декодирует JSONB в разреженный набор значений.
func decodeValues(raw []byte) (ucworkconfig.Values, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return ucworkconfig.Values{}, nil
	}
	values := ucworkconfig.Values{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("decode workconfig values: %w", err)
	}
	if values == nil {
		values = ucworkconfig.Values{}
	}
	return values, nil
}
