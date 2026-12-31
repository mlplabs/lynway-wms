package workconfig

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	ucworkconfig "github.com/mlplabs/lynway-wms/internal/usecases/workconfig"
)

const workplaceColumns = `id, user_id, zone_id, preset_id, values`

type pgStore struct {
	conn *sql.DB
}

// NewStore создаёт PostgreSQL-хранилище настроек workconfig.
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

// GetWorkplace возвращает рабочее место по идентификатору или ErrNotFound.
func (s *pgStore) GetWorkplace(ctx context.Context, id int) (*ucworkconfig.Workplace, error) {
	row := s.conn.QueryRowContext(ctx, `SELECT `+workplaceColumns+` FROM workconfig_workplaces WHERE id = $1`, id)
	wp, err := scanWorkplace(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ucworkconfig.ErrNotFound
		}
		return nil, fmt.Errorf("get workconfig workplace %d: %w", id, err)
	}
	return wp, nil
}

// FindUserDefaultWorkplace ищет неявное рабочее место пользователя; при отсутствии возвращает nil, nil.
func (s *pgStore) FindUserDefaultWorkplace(ctx context.Context, userID int) (*ucworkconfig.Workplace, error) {
	row := s.conn.QueryRowContext(ctx, `
		SELECT `+workplaceColumns+`
		FROM workconfig_workplaces
		WHERE user_id = $1 AND zone_id IS NULL`, userID)
	wp, err := scanWorkplace(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find user workconfig workplace %d: %w", userID, err)
	}
	return wp, nil
}

// FindZoneWorkplace ищет рабочее место зоны; при отсутствии возвращает nil, nil.
func (s *pgStore) FindZoneWorkplace(ctx context.Context, zoneID int) (*ucworkconfig.Workplace, error) {
	row := s.conn.QueryRowContext(ctx, `
		SELECT `+workplaceColumns+`
		FROM workconfig_workplaces
		WHERE zone_id = $1`, zoneID)
	wp, err := scanWorkplace(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("find zone workconfig workplace %d: %w", zoneID, err)
	}
	return wp, nil
}

// EnsureUserDefaultWorkplace возвращает или создаёт неявное рабочее место пользователя атомарно.
func (s *pgStore) EnsureUserDefaultWorkplace(ctx context.Context, userID int) (*ucworkconfig.Workplace, error) {
	row := s.conn.QueryRowContext(ctx, `
		INSERT INTO workconfig_workplaces (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) WHERE user_id IS NOT NULL
		DO UPDATE SET updated_at = workconfig_workplaces.updated_at
		RETURNING `+workplaceColumns, userID)
	wp, err := scanWorkplace(row)
	if err != nil {
		return nil, fmt.Errorf("ensure user workconfig workplace %d: %w", userID, err)
	}
	return wp, nil
}

// EnsureZoneWorkplace возвращает или создаёт рабочее место зоны атомарно.
func (s *pgStore) EnsureZoneWorkplace(ctx context.Context, zoneID int) (*ucworkconfig.Workplace, error) {
	row := s.conn.QueryRowContext(ctx, `
		INSERT INTO workconfig_workplaces (zone_id)
		VALUES ($1)
		ON CONFLICT (zone_id) WHERE zone_id IS NOT NULL
		DO UPDATE SET updated_at = workconfig_workplaces.updated_at
		RETURNING `+workplaceColumns, zoneID)
	wp, err := scanWorkplace(row)
	if err != nil {
		return nil, fmt.Errorf("ensure zone workconfig workplace %d: %w", zoneID, err)
	}
	return wp, nil
}

// UpdateWorkplace обновляет привязку к пресету и значения рабочего места.
func (s *pgStore) UpdateWorkplace(ctx context.Context, workplace ucworkconfig.Workplace) error {
	raw, err := encodeValues(workplace.Values)
	if err != nil {
		return err
	}
	res, err := s.conn.ExecContext(ctx, `
		UPDATE workconfig_workplaces
		SET preset_id = $1,
		    values = $2::jsonb,
		    updated_at = NOW()
		WHERE id = $3`, workplace.PresetID, raw, workplace.ID)
	if err != nil {
		return fmt.Errorf("update workconfig workplace %d: %w", workplace.ID, err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ucworkconfig.ErrNotFound
	}
	return nil
}

// DeleteWorkplace удаляет рабочее место по идентификатору.
func (s *pgStore) DeleteWorkplace(ctx context.Context, id int) error {
	res, err := s.conn.ExecContext(ctx, `DELETE FROM workconfig_workplaces WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete workconfig workplace %d: %w", id, err)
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

// scanWorkplace читает строку рабочего места с nullable-полями и декодирует значения.
func scanWorkplace(scanner interface{ Scan(...any) error }) (*ucworkconfig.Workplace, error) {
	var (
		wp                     ucworkconfig.Workplace
		userID, zoneID, preset sql.NullInt64
		raw                    []byte
	)
	if err := scanner.Scan(&wp.ID, &userID, &zoneID, &preset, &raw); err != nil {
		return nil, err
	}
	if userID.Valid {
		v := int(userID.Int64)
		wp.UserID = &v
	}
	if zoneID.Valid {
		v := int(zoneID.Int64)
		wp.ZoneID = &v
	}
	if preset.Valid {
		v := int(preset.Int64)
		wp.PresetID = &v
	}
	values, err := decodeValues(raw)
	if err != nil {
		return nil, err
	}
	wp.Values = values
	return &wp, nil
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
