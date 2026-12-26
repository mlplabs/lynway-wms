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
//	@Summary		Авторизация пользователя
//	@Description	Проверяет учетные данные (и пароль, если require_password=true) и возвращает JWT-токен. Проверка выполняется на стороне сервера.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.LoginRequest	true	"Учетные данные пользователя"
//	@Success		200		{object}	object{data=dto.LoginResponse}
//	@Failure		400		{object}	object{error=object{code=string,message=string}}	"Некорректный запрос или авторизация отключена"
//	@Failure		401		{object}	object{error=object{code=string,message=string}}	"Неверный логин или пароль"
//	@Failure		403		{object}	object{error=object{code=string,message=string}}	"Учетная запись заблокирована"
//	@Failure		501		{object}	object{error=object{code=string,message=string}}	"Внешняя авторизация не реализована"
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

// getMe
// @Tags auth
// @Summary возвращает профиль текущего пользователя
// @Router /api/v1/auth/me [get]
// @Success 200 {object} wrapper.Data{data=dto.MeResponse} "профиль пользователя"
func (h *ServiceHandler) getMe(w http.ResponseWriter, r *http.Request) (any, error) {
	userID := model.UserIdFromContext(r.Context())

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
