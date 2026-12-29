package print

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

type pgPrint struct {
	conn *sql.DB
}

func NewPrintRepository(conn *sql.DB) *pgPrint {
	return &pgPrint{
		conn: conn,
	}
}

const agentColumns = `id, COALESCE(name, ''), type, description, COALESCE(token, ''), is_active,
	last_seen_at, created_at, updated_at`

func scanAgent(scanner interface{ Scan(...any) error }) (*model.Agent, error) {
	res := model.Agent{}
	err := scanner.Scan(
		&res.Id,
		&res.Name,
		&res.Type,
		&res.Description,
		&res.Token,
		&res.IsActive,
		&res.LastSeenAt,
		&res.CreatedAt,
		&res.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (r *pgPrint) GetAgent(ctx context.Context, token string) (*model.Agent, error) {
	query := `SELECT ` + agentColumns + ` FROM agents WHERE token = $1 AND is_active = true`

	res, err := scanAgent(r.conn.QueryRowContext(ctx, query, token))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgErr.NewErrorNoRows(err)
		}
		return nil, err
	}
	return res, nil
}

func (r *pgPrint) ListAgents(ctx context.Context) ([]model.Agent, error) {
	query := `SELECT ` + agentColumns + ` FROM agents ORDER BY name, id`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}
	defer rows.Close()

	res := make([]model.Agent, 0)
	for rows.Next() {
		agent, err := scanAgent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan agent: %w", err)
		}
		res = append(res, *agent)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agents: %w", err)
	}
	return res, nil
}

func (r *pgPrint) GetAgentByID(ctx context.Context, id int) (*model.Agent, error) {
	query := `SELECT ` + agentColumns + ` FROM agents WHERE id = $1`

	res, err := scanAgent(r.conn.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgErr.NewErrorNoRows(err)
		}
		return nil, fmt.Errorf("get agent %d: %w", id, err)
	}
	return res, nil
}

func (r *pgPrint) CreateAgent(ctx context.Context, p *dbo.CreateAgentParams) (*model.Agent, error) {
	query := `
		INSERT INTO agents (name, type, description, token, is_active, created_by, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $6)
		RETURNING ` + agentColumns

	res, err := scanAgent(r.conn.QueryRowContext(ctx, query,
		p.Name, p.Type, p.Description, p.Token, p.IsActive, p.CreatedBy,
	))
	if err != nil {
		return nil, fmt.Errorf("create agent: %w", err)
	}
	return res, nil
}

func (r *pgPrint) UpdateAgent(ctx context.Context, p *dbo.UpdateAgentParams) error {
	query := `
		UPDATE agents
		SET name = $1,
		    type = $2,
		    description = $3,
		    is_active = $4,
		    updated_by = $5,
		    updated_at = NOW()
		WHERE id = $6`

	res, err := r.conn.ExecContext(ctx, query, p.Name, p.Type, p.Description, p.IsActive, p.UpdatedBy, p.ID)
	if err != nil {
		return fmt.Errorf("update agent %d: %w", p.ID, err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return pkgErr.NewErrorNoRows(sql.ErrNoRows)
	}
	return nil
}

// CreateAgentInfo обновление информации об агенте и принтерах
func (r *pgPrint) CreateAgentInfo(ctx context.Context, p *dbo.CreateAgentInfoParams) error {
	var agentId, printerId int

	query := `INSERT INTO agents (name, token, type, created_by, last_seen_at)
			  VALUES ('unnamed', $1, 'print', $2, NOW())
              ON CONFLICT (token) DO UPDATE SET last_seen_at = NOW()
			  RETURNING id`

	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	err = tx.QueryRowContext(ctx, query, p.Token, p.CreatedBy).Scan(&agentId)
	if err != nil {
		return err
	}

	if p.Printers != nil {
		for _, prn := range p.Printers {
			queryPrn := `INSERT INTO printers (agent_id, cups_name, display_name, type, last_seen_at)
					VALUES ($1::text, $2, $3, COALESCE(NULLIF($4, ''), 'thermal'), NOW())
					ON CONFLICT (agent_id, cups_name)
					DO UPDATE SET display_name = EXCLUDED.display_name,
					              type = COALESCE(NULLIF($4, ''), printers.type),
					              last_seen_at = NOW()
					RETURNING id`

			err = tx.QueryRowContext(ctx, queryPrn, agentId, prn.Name, prn.Name, prn.Type).Scan(&printerId)
			if err != nil {
				return fmt.Errorf("failed to printer update, agent: %d, printer: %s, err: %v", agentId, prn.Name, err)
			}
		}
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit agent info, agent: %d, printer: %d, err: %v", agentId, printerId, err)
	}

	return nil
}

// UpdateAgentToken обновляет токен агента по ID
func (r *pgPrint) UpdateAgentToken(ctx context.Context, agentId int, token string, updatedBy *int) error {
	query := `UPDATE agents SET token = $2, updated_by = $3, updated_at = NOW() WHERE id = $1;`

	res, err := r.conn.ExecContext(ctx, query, agentId, token, updatedBy)
	if err != nil {
		return fmt.Errorf("failed to update agent token, agent: %d, err: %v", agentId, err)
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return pkgErr.NewErrorNoRows(sql.ErrNoRows)
	}
	return nil
}

// TouchAgentLastSeen фиксирует последнюю активность агента.
func (r *pgPrint) TouchAgentLastSeen(ctx context.Context, agentId int) error {
	_, err := r.conn.ExecContext(ctx, `UPDATE agents SET last_seen_at = NOW() WHERE id = $1`, agentId)
	if err != nil {
		return fmt.Errorf("touch agent last seen %d: %w", agentId, err)
	}
	return nil
}

func (r *pgPrint) GetPrintTaskWithLock(ctx context.Context, agentId int) (int, error) {
	var res int

	query := `UPDATE print_jobs SET status = $3 WHERE id = (
			  	SELECT id  
					FROM print_jobs 
           			WHERE printer_id IN (
						SELECT id FROM printers WHERE agent_id = $1::text
					) 
					AND status = $2
					ORDER BY id ASC LIMIT 1 
					FOR UPDATE SKIP LOCKED
			  ) RETURNING id`
	err := r.conn.QueryRowContext(ctx, query, agentId, int(dto.PrintTaskStatusPending), int(dto.PrintTaskStatusProcessing)).
		Scan(&res)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, pkgErr.NewErrorNoRows(err)
		}
		return 0, err
	}
	return res, nil
}

func (r *pgPrint) GetPrintTaskById(ctx context.Context, taskId int) (*model.PrintQueueTask, error) {
	res := model.PrintQueueTask{
		Printer: &model.Printer{},
	}

	query := `SELECT q.id, q.print_type, q.entity_id, q.entity_type_id, q.printer_id, p.display_name, p.agent_id
				FROM print_jobs q
				LEFT JOIN printers p ON p.id = q.printer_id
				WHERE q.id = $1;`

	err := r.conn.QueryRowContext(ctx, query, taskId).
		Scan(&res.Id, &res.PrintType, &res.EntityId, &res.EntityTypeId,
			&res.Printer.Id, &res.Printer.Name, &res.Printer.AgentId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgErr.NewErrorNoRows(err)
		}

		return nil, err
	}
	return &res, nil
}

// ListPrinters возвращает список принтеров для выбора в профиле.
func (r *pgPrint) ListPrinters(ctx context.Context) ([]model.Printer, error) {
	query := `SELECT id, display_name, type, is_online FROM printers ORDER BY id`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list printers: %w", err)
	}
	defer rows.Close()

	res := make([]model.Printer, 0)
	for rows.Next() {
		var p model.Printer
		if err := rows.Scan(&p.Id, &p.Name, &p.Type, &p.IsOnline); err != nil {
			return nil, fmt.Errorf("scan printer: %w", err)
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate printers: %w", err)
	}
	return res, nil
}

// ListPrintJobs возвращает задания печати в порядке убывания ID.
func (r *pgPrint) ListPrintJobs(ctx context.Context) ([]model.PrintJobRow, error) {
	query := `
		SELECT j.id,
		       j.printer_id,
		       p.display_name,
		       p.type,
		       j.print_type,
		       j.status,
		       j.error_text,
		       j.created_by,
		       u.name,
		       j.created_at
		FROM print_jobs j
		LEFT JOIN printers p ON p.id = j.printer_id
		LEFT JOIN users u ON u.id = j.created_by
		ORDER BY j.id DESC`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list print jobs: %w", err)
	}
	defer rows.Close()

	res := make([]model.PrintJobRow, 0)
	for rows.Next() {
		var job model.PrintJobRow
		if err := rows.Scan(
			&job.Id,
			&job.PrinterId,
			&job.PrinterName,
			&job.PrinterType,
			&job.PrintType,
			&job.Status,
			&job.ErrorText,
			&job.CreatedBy,
			&job.CreatedByName,
			&job.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan print job: %w", err)
		}
		res = append(res, job)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate print jobs: %w", err)
	}
	return res, nil
}

// UpdatePrintTaskStatus обновление статуса задания на печать
func (r *pgPrint) UpdatePrintTaskStatus(ctx context.Context, status *model.PrintTaskStatus) error {
	query := `UPDATE print_jobs SET status = $1 WHERE id = $2;`

	_, err := r.conn.ExecContext(ctx, query, status.Status, status.Id)
	if err != nil {
		return fmt.Errorf("failed to update print task status, task: %d, err: %v", status.Id, err)
	}

	return nil
}

func (r *pgPrint) EnqueuePrintJobs(
	ctx context.Context,
	printerID, printType, entityTypeID int,
	entityIDs []int,
	createdBy *int,
) (int, error) {
	if len(entityIDs) == 0 {
		return 0, nil
	}

	var firstJobID int
	err := r.conn.QueryRowContext(ctx, `
		WITH inserted AS (
			INSERT INTO print_jobs (
				printer_id, print_type, entity_type_id, entity_id, copies, status, created_by
			)
			SELECT
				$1, $2, $3, unnest($4::int[]), 1, 0, $5
			RETURNING id
		)
		SELECT COALESCE(MIN(id), 0) FROM inserted
	`, printerID, printType, entityTypeID, pq.Array(entityIDs), createdBy).Scan(&firstJobID)
	if err != nil {
		return 0, fmt.Errorf("enqueue print jobs: %w", err)
	}

	return firstJobID, nil
}
