package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// login godoc
//
//	@Summary		Локальная авторизация пользователя
//	@Description	Выполняет вход по логину/табельному номеру (и паролю, если require_password=true) в режиме auth.mode=local и возвращает JWT-токен.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LoginRequest	true	"Учетные данные пользователя"
//	@Success		200		{object}	object{data=dto.LoginResponse}
//	@Failure		400		{object}	object{error=object{code=string,message=string}}	"Некорректный запрос или локальный вход отключен"
//	@Failure		401		{object}	object{error=object{code=string,message=string}}	"Неверный логин или пароль"
//	@Failure		403		{object}	object{error=object{code=string,message=string}}	"Учетная запись заблокирована"
//	@Router			/api/v1/auth/login [post]
func (h *ServiceHandler) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}

	req.Login = strings.TrimSpace(req.Login)
	if req.Login == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("login is required"))
	}

	token, user, err := h.service.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		return nil, mapAuthError(err)
	}

	return &dto.LoginResponse{
		Token: token,
		User: dto.LoginUserDTO{
			ID:   user.ID,
			Name: user.Name,
		},
	}, nil
}

func mapAuthError(err error) error {
	switch {
	case errors.Is(err, model.ErrInvalidCredentials):
		return pkgErr.NewUnauthorized(err)
	case errors.Is(err, model.ErrUserInactive):
		return pkgErr.NewForbidden(err)
	default:
		return err
	}
}

// getMe
// @Tags auth
// @Summary возвращает профиль текущего пользователя
// @Router /api/v1/auth/me [get]
// @Success 200 {object} wrapper.Data{data=dto.MeResponse} "профиль пользователя"
func (h *ServiceHandler) getMe(w http.ResponseWriter, r *http.Request) (any, error) {
	userID := model.UserIdFromContext(r.Context()) // подставьте ваш хелпер контекста

	user, err := h.service.GetMe(r.Context(), userID)
	if err != nil {
		return nil, err
	}

	return meToDTO(user), nil
}

func meToDTO(in *model.Me) *dto.MeResponse {
	if in == nil {
		return nil
	}

	return &dto.MeResponse{
		ID:       in.ID,
		Login:    in.Login,
		Name:     in.Name,
		IsActive: in.IsActive,
	}
}

func (h *ServiceHandler) Logout(w http.ResponseWriter, r *http.Request) (any, error) {
	return nil, nil
}
