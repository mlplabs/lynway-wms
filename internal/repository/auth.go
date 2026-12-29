package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func (r *pgRepository) GetUserByLogin(ctx context.Context, login string) (*model.UserInfo, error) {
	const query = `
		SELECT id, login, name, password_hash, external_sub, is_active, must_change_password
		FROM users
		WHERE login = $1
	`

	return r.scanUserInfo(ctx, query, login)
}

func (r *pgRepository) GetUserByExternalSub(ctx context.Context, externalSub string) (*model.UserInfo, error) {
	const query = `
		SELECT id, login, name, password_hash, external_sub, is_active, must_change_password
		FROM users
		WHERE external_sub = $1
	`

	return r.scanUserInfo(ctx, query, externalSub)
}

func (r *pgRepository) scanUserInfo(ctx context.Context, query string, arg any) (*model.UserInfo, error) {
	var u model.UserInfo

	err := r.conn.QueryRowContext(ctx, query, arg).Scan(
		&u.ID,
		&u.Login,
		&u.Name,
		&u.PasswordHash,
		&u.ExternalSub,
		&u.IsActive,
		&u.MustChangePassword,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &u, nil
}
