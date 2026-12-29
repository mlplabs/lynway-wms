package wms

import (
	"context"
	"fmt"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms/users"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) GetUsers(ctx context.Context) ([]dto.User, error) {
	users, err := s.whs.GetUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("get users error: %w", err)
	}

	res := make([]dto.User, 0, len(users))

	for _, u := range users {
		res = append(res, dto.User{
			ID:                 u.ID,
			Login:              u.Login,
			Name:               u.Name,
			IsActive:           u.IsActive,
			MustChangePassword: u.MustChangePassword,
		})
	}
	return res, nil
}

func (s *Service) CreateUser(ctx context.Context, user *dto.CreateUserRequest) (int, error) {
	if s.cfg != nil && !s.cfg.IsAuthDisable() && s.cfg.Auth.RequirePassword &&
		(user.Password == nil || *user.Password == "") {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("password is required"))
	}

	passwordHash, err := users.HashOptionalPassword(user.Password)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	res, err := s.whs.CreateUser(ctx, &dbo.CreateUserParams{
		Login:              user.Login,
		Name:               user.Name,
		PasswordHash:       passwordHash,
		IsActive:           user.IsActive,
		MustChangePassword: user.MustChangePassword,
		CreatedBy:          model.UserIdPtrFromContext(ctx),
	})
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}
	return res, nil
}

func (s *Service) UpdateUser(ctx context.Context, user *dto.UpdateUserRequest) error {
	passwordHash, err := users.HashOptionalPassword(user.Password)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	err = s.whs.UpdateUser(ctx, &dbo.UpdateUserParams{
		ID:                 user.ID,
		Login:              user.Login,
		Name:               user.Name,
		PasswordHash:       passwordHash,
		IsActive:           user.IsActive,
		MustChangePassword: user.MustChangePassword,
		UpdatedBy:          model.UserIdPtrFromContext(ctx),
	})
	if err != nil {
		return fmt.Errorf("error updating user: %w", err)
	}
	return nil
}
