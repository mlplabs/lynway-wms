package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
)

func (r *pgRepository) GetUserByID(ctx context.Context, id int) (*dbo.User, error) {
	const query = `SELECT id, login, name, is_active FROM users WHERE id = $1`
	var u dbo.User
	err := r.conn.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Login, &u.Name, &u.IsActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *pgRepository) GetUsers(ctx context.Context) ([]dbo.User, error) {
	query := `SELECT id, login, name, is_active FROM users`

	res, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get users query error: %w", err)
	}
	defer res.Close()

	var users []dbo.User

	for res.Next() {
		user := dbo.User{}

		err = res.Scan(&user.ID, &user.Login, &user.Name, &user.IsActive)
		if err != nil {
			return nil, fmt.Errorf("get users scan error: %w", err)
		}

		users = append(users, user)
	}

	if err = res.Err(); err != nil {
		return nil, fmt.Errorf("get users error: %w", err)
	}

	return users, nil
}

func (r *pgRepository) CreateUser(ctx context.Context, p *dbo.CreateUserParams) (int, error) {
	var res int
	query := `INSERT INTO users (login, name, password_hash, external_sub, is_active, created_by) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`

	err := r.conn.QueryRowContext(ctx, query, p.Login, p.Name, p.PasswordHash, p.ExternalSub, p.IsActive, p.CreatedBy).Scan(&res)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}

	return res, nil
}

func (r *pgRepository) UpdateUser(ctx context.Context, p *dbo.UpdateUserParams) error {
	query := `
		UPDATE users
		SET login = $1,
		    name = $2,
		    password_hash = COALESCE($3, password_hash),
		    is_active = $4,
		    updated_by = $5,
		    updated_at = NOW()
		WHERE id = $6`

	_, err := r.conn.ExecContext(ctx, query, p.Login, p.Name, p.PasswordHash, p.IsActive, p.UpdatedBy, p.ID)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}
