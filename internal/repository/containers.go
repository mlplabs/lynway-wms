package repository

import (
	"context"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) CreateContainer(ctx context.Context, p *dbo.CreateContainerParams) (*model.ContainerMeta, error) {
	var res model.ContainerMeta

	const query = `
		WITH next_id AS (
    		SELECT nextval(pg_get_serial_sequence('public.containers', 'id')) AS id
		)
		INSERT INTO public.containers (id, name, type, parent_id, root_id, depth, created_by)
		SELECT id, $1, $2, 0, id, 0, $3
		FROM next_id
		RETURNING id, parent_id, root_id, depth;`
	err := r.conn.QueryRowContext(ctx, query, p.Name, p.Type, p.CreatedBy).Scan(&res.ID, &res.ParentID, &res.RootID, &res.Depth)
	if err != nil {
		return nil, fmt.Errorf("create container: %w", err)
	}

	return &res, nil
}

func (r *pgRepository) UpdateContainerName(ctx context.Context, id int, name string, updatedBy *int) error {
	res, err := r.conn.ExecContext(ctx, `
		UPDATE public.containers
		SET name = $1,
		    updated_by = $2
		WHERE id = $3
	`, name, updatedBy, id)
	if err != nil {
		return fmt.Errorf("update container %d name: %w", id, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return ErrNotFound
	}

	return nil
}
