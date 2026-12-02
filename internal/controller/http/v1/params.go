package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	httpInternal "github.com/mlplabs/lynway-wms/internal/controller/http"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

const (
	idParam             = "id"
	imageIdParam        = "imageId"
	queryParam          = "q"
	suggestLimitParam   = "l"
	defaultLimitSuggest = 10
)

func getQueryParam(r *http.Request) string {
	return r.URL.Query().Get(queryParam)
}

func getLimitSuggestParam(r *http.Request) (int, error) {
	limitParam := r.URL.Query().Get(suggestLimitParam)
	if limitParam == "" {
		return defaultLimitSuggest, nil
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", suggestLimitParam, err))
	}

	return limit, nil
}

func getLoginUserRequest(r *http.Request) (*model.LoginUserRequest, error) {
	req := dto.LoginUserRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.LoginUserRequest{
		Email:    req.Email,
		Password: req.Password,
	}, nil
}

func getRefreshUserRequest(r *http.Request) (*model.RefreshUserRequest, error) {
	req := dto.RefreshUserRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	return &model.RefreshUserRequest{
		RefreshToken: req.RefreshToken,
	}, nil
}

func getDecodeRequest(r *http.Request) (*dto.DecodeRequest, error) {
	data := dto.DecodeRequest{}

	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("failed to decode request body: %w", err))
	}

	return &data, nil
}

func getIdParam(r *http.Request) (int, error) {
	param := chi.URLParam(r, idParam)
	if param == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is required", idParam))
	}

	id, err := strconv.Atoi(param)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", idParam, err))
	}

	return id, nil
}

func getImageIdParam(r *http.Request) (int, error) {
	param := chi.URLParam(r, imageIdParam)
	if param == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is required", idParam))
	}

	id, err := strconv.Atoi(param)
	if err != nil || id <= 0 {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", idParam, err))
	}

	return id, nil
}

func getAgentInfoRequest(r *http.Request) (*model.AgentInfo, error) {
	req := dto.AgentInfoRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	res := model.AgentInfo{}

	return res.FromDTO(&req), nil
}

func getUpdateTaskStatusRequest(r *http.Request) (*model.PrintTaskStatus, error) {
	req := dto.UpdatePrintTaskStatusRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	res := model.PrintTaskStatus{}

	return res.FromDTO(&req), nil
}

func getAccessToken(r *http.Request) (string, error) {
	val := r.Context().Value(httpInternal.AccessTokenKey{})

	tokenStr, ok := val.(string)
	if !ok {
		return "", pkgErr.NewUnauthorized(errors.New("missing access token"))
	}
	return tokenStr, nil
}

func getCreateUserRequest(r *http.Request) (*dto.CreateUserRequest, error) {
	req := dto.CreateUserRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	if req.Login == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("login is required"))
	}

	return &req, nil
}

func getUpdateUserRequest(r *http.Request) (*dto.UpdateUserRequest, error) {
	req := dto.UpdateUserRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	if req.Login == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("login is required"))
	}

	return &req, nil
}
