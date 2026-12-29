package v1

import (
	"net/http"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// getUsers
// @Tags Users
// @Summary список пользователей
// @Router /api/v1/users [get]
// @Success 200 {object} wrapper.Data{data=[]dto.User} "список пользователей"
func (h *ServiceHandler) getUsers(w http.ResponseWriter, r *http.Request) (any, error) {
	users, err := h.service.GetUsers(r.Context())
	if err != nil {
		return nil, err
	}

	return users, nil
}

// createUser
// @Tags Users
// @Summary создание пользователя
// @Router /api/v1/users [post]
// @Param request body dto.CreateUserRequest true "данные пользователя"
// @Success 200 {object} wrapper.Data{data=dto.CreateUserResponse} "идентификатор созданного пользователя"
func (h *ServiceHandler) createUser(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := getCreateUserRequest(r)
	if err != nil {
		return nil, err
	}

	id, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		return nil, err
	}

	return &dto.CreateUserResponse{ID: id}, nil
}

// updateUser
// @Tags Users
// @Summary обновление пользователя
// @Router /api/v1/users/{id} [patch]
// @Param id path int true "идентификатор пользователя"
// @Param request body dto.UpdateUserRequest true "данные пользователя"
// @Success 200 {object} wrapper.Data{data=dto.User} "обновленные данные пользователя"
func (h *ServiceHandler) updateUser(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}

	req, err := getUpdateUserRequest(r)
	if err != nil {
		return nil, err
	}

	req.ID = id

	if err := h.service.UpdateUser(r.Context(), req); err != nil {
		return nil, err
	}

	return &dto.User{
		ID:                 req.ID,
		Login:              req.Login,
		Name:               req.Name,
		IsActive:           req.IsActive,
		MustChangePassword: req.MustChangePassword,
	}, nil
}
