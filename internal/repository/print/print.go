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

func (r *pgPrint) GetAgent(ctx context.Context, token string) (*model.Agent, error) {
	res := model.Agent{}
	query := `SELECT id, name, token FROM agents WHERE token = $1;`

	err := r.conn.QueryRowContext(ctx, query, token).Scan(&res.Id, &res.Name, &res.Token)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, pkgErr.NewErrorNoRows(err)
		}
		return nil, err
	}
	return &res, nil
}

// CreateAgentInfo обновление информации об агенте и принтерах
func (r *pgPrint) CreateAgentInfo(ctx context.Context, p *dbo.CreateAgentInfoParams) error {
	var agentId, printerId int

	query := `INSERT INTO agents (name, token, created_by) VALUES ('unnamed', $1, $2) 
                  	ON CONFLICT (token) DO UPDATE SET name = excluded.name, created_by = excluded.created_by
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
			queryPrn := `INSERT INTO printers (agent_id, cups_name, display_name) VALUES ($1, $2, $3)
					ON CONFLICT (agent_id, cups_name) DO UPDATE SET cups_name = excluded.cups_name RETURNING id`

			err = tx.QueryRowContext(ctx, queryPrn, agentId, prn.Name, prn.Name).Scan(&printerId)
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
	query := `UPDATE agents SET token = $2, updated_by = $3 WHERE id = $1;`

	_, err := r.conn.ExecContext(ctx, query, agentId, token, updatedBy)
	if err != nil {
		return fmt.Errorf("failed to update agent token, task: %d, err: %v", agentId, err)
	}
	return nil
}

func (r *pgPrint) GetPrintTaskWithLock(ctx context.Context, agentId int) (int, error) {
	var res int

	query := `UPDATE print_jobs SET status = $3 WHERE id = (
			  	SELECT id  
					FROM print_jobs 
           			WHERE printer_id IN (
						SELECT id FROM printers WHERE agent_id = $1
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

	query := `SELECT q.id, q.print_type, q.entity_id, q.entity_type_id, q.printer_id, p.name, p.agent_id 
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
