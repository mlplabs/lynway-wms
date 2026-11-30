package repository

import (
	"context"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) CreateContainer(ctx context.Context, p *dbo.CreateContainerParams) (*model.ContainerMeta, error) {
	var res model.ContainerMeta

	err := r.conn.QueryRowContext(ctx, `
		WITH ins AS (
			INSERT INTO public.containers (name, type, parent_id, root_id, depth, created_by)
			VALUES ($1, $2, 0, 0, 0, $3)
			RETURNING id, parent_id, depth
		)
		UPDATE public.containers c
		SET root_id = ins.id
		FROM ins
		WHERE c.id = ins.id
		RETURNING c.id, c.parent_id, c.root_id, c.depth
	`, p.Name, p.Type, p.CreatedBy).Scan(&res.ID, &res.ParentID, &res.RootID, &res.Depth)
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
