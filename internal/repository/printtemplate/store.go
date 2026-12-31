package printtemplate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/usecases/printcfg"
	ucprinttemplate "github.com/mlplabs/lynway-wms/internal/usecases/printtemplate"
)

const templateColumns = `id, name, print_type, body, media_kind, width_mm, height_mm,
	created_by, updated_by, created_at, updated_at`

type pgStore struct {
	conn *sql.DB
}

// NewStore создаёт PostgreSQL-хранилище каталога шаблонов печати.
func NewStore(conn *sql.DB) *pgStore {
	return &pgStore{conn: conn}
}

// List возвращает все текущие шаблоны в порядке возрастания идентификаторов.
func (s *pgStore) List(ctx context.Context) ([]ucprinttemplate.Template, error) {
	rows, err := s.conn.QueryContext(ctx, `
		SELECT `+templateColumns+`
		FROM print_templates
		ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list print templates: %w", err)
	}
	defer rows.Close()

	res := make([]ucprinttemplate.Template, 0)
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("scan print template: %w", err)
		}
		res = append(res, *tpl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate print templates: %w", err)
	}
	return res, nil
}

// Get возвращает шаблон по идентификатору или ErrNotFound.
func (s *pgStore) Get(ctx context.Context, id int) (*ucprinttemplate.Template, error) {
	row := s.conn.QueryRowContext(ctx, `
		SELECT `+templateColumns+`
		FROM print_templates
		WHERE id = $1`, id)
	tpl, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ucprinttemplate.ErrNotFound
		}
		return nil, fmt.Errorf("get print template %d: %w", id, err)
	}
	return tpl, nil
}

// Create сохраняет новый шаблон и возвращает его с присвоенными полями.
func (s *pgStore) Create(ctx context.Context, tpl *ucprinttemplate.Template) (*ucprinttemplate.Template, error) {
	row := s.conn.QueryRowContext(ctx, `
		INSERT INTO print_templates (
			name, print_type, body, media_kind, width_mm, height_mm, created_by, updated_by
		)
		VALUES ($1, $2, $3::jsonb, $4, $5, $6, $7, $8)
		RETURNING `+templateColumns,
		tpl.Name,
		tpl.PrintType,
		string(tpl.Body),
		tpl.Media.Kind,
		tpl.Media.WidthMM,
		tpl.Media.HeightMM,
		tpl.CreatedBy,
		tpl.UpdatedBy,
	)
	created, err := scanTemplate(row)
	if err != nil {
		return nil, fmt.Errorf("create print template: %w", err)
	}
	return created, nil
}

// Update перезаписывает текущее состояние шаблона без сохранения истории версий.
func (s *pgStore) Update(ctx context.Context, tpl *ucprinttemplate.Template) (*ucprinttemplate.Template, error) {
	row := s.conn.QueryRowContext(ctx, `
		UPDATE print_templates
		SET name = $1,
		    print_type = $2,
		    body = $3::jsonb,
		    media_kind = $4,
		    width_mm = $5,
		    height_mm = $6,
		    updated_by = $7,
		    updated_at = NOW()
		WHERE id = $8
		RETURNING `+templateColumns,
		tpl.Name,
		tpl.PrintType,
		string(tpl.Body),
		tpl.Media.Kind,
		tpl.Media.WidthMM,
		tpl.Media.HeightMM,
		tpl.UpdatedBy,
		tpl.ID,
	)
	updated, err := scanTemplate(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ucprinttemplate.ErrNotFound
		}
		return nil, fmt.Errorf("update print template %d: %w", tpl.ID, err)
	}
	return updated, nil
}

// Delete удаляет шаблон по идентификатору или возвращает ErrNotFound.
func (s *pgStore) Delete(ctx context.Context, id int) error {
	res, err := s.conn.ExecContext(ctx, `DELETE FROM print_templates WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete print template %d: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete print template %d rows affected: %w", id, err)
	}
	if affected == 0 {
		return ucprinttemplate.ErrNotFound
	}
	return nil
}

// scanTemplate читает строку таблицы шаблонов.
func scanTemplate(scanner interface{ Scan(...any) error }) (*ucprinttemplate.Template, error) {
	var (
		tpl                  ucprinttemplate.Template
		body                 []byte
		printType            string
		mediaKind            string
		createdBy, updatedBy sql.NullInt64
	)
	if err := scanner.Scan(
		&tpl.ID,
		&tpl.Name,
		&printType,
		&body,
		&mediaKind,
		&tpl.Media.WidthMM,
		&tpl.Media.HeightMM,
		&createdBy,
		&updatedBy,
		&tpl.CreatedAt,
		&tpl.UpdatedAt,
	); err != nil {
		return nil, err
	}
	tpl.PrintType = printcfg.PrintType(printType)
	tpl.Media.Kind = printcfg.MediaKind(mediaKind)
	if body != nil {
		tpl.Body = make([]byte, len(body))
		copy(tpl.Body, body)
	}
	if createdBy.Valid {
		v := int(createdBy.Int64)
		tpl.CreatedBy = &v
	}
	if updatedBy.Valid {
		v := int(updatedBy.Int64)
		tpl.UpdatedBy = &v
	}
	return &tpl, nil
}
