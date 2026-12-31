package v1

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	httpInternal "github.com/mlplabs/lynway-wms/internal/controller/http"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

const (
	defaultListLimit  = 50
	maxListLimit      = 200
	defaultScaleParam = 8
)

const (
	defaultLimitSuggest = 10
)

// decodeJSONBody декодирует JSON-тело запроса и возвращает ошибку 400 при неверном формате.
func decodeJSONBody(r *http.Request, dst any) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
	}
	return nil
}

func getQueryParam(r *http.Request, required bool) (string, error) {
	res := r.URL.Query().Get(dto.QueryParam)
	if required && strings.TrimSpace(res) == "" {
		return "", pkgErr.NewBadRequest(fmt.Errorf("query parameter %s is required", dto.QueryParam))
	}

	return res, nil
}

func getCursorParam(r *http.Request, required bool) (string, error) {
	res := r.URL.Query().Get(dto.CursorParam)
	if required && strings.TrimSpace(res) == "" {
		return "", pkgErr.NewBadRequest(fmt.Errorf("query parameter %s is required", dto.CursorParam))
	}

	return res, nil
}

func getTagParam(r *http.Request) string {
	return r.URL.Query().Get(dto.TagParam)
}

func getScaleParam(r *http.Request, required bool) (int, error) {
	res := r.URL.Query().Get(dto.ScaleParam)
	if required && strings.TrimSpace(res) == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("query parameter %s is required", dto.ScaleParam))
	}

	scale, err := strconv.Atoi(res)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", dto.ScaleParam, err))
	}

	if scale == 0 {
		return defaultScaleParam, nil
	}

	if scale < 2 || scale > 20 {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("scale must be between 2 and 20"))
	}

	return scale, nil
}

func getLimitParam(r *http.Request, defaultLimit int) (int, error) {
	limitParam := r.URL.Query().Get(dto.LimitParam)
	if limitParam == "" {
		return defaultLimit, nil
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", dto.LimitParam, err))
	}

	return limit, nil
}

func getLimitSuggestParam(r *http.Request) (int, error) {
	limitParam := r.URL.Query().Get(dto.LimitParam)
	if limitParam == "" {
		return defaultLimitSuggest, nil
	}

	limit, err := strconv.Atoi(limitParam)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", dto.LimitParam, err))
	}

	return limit, nil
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
	param := chi.URLParam(r, dto.IdParam)
	if param == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is required", dto.IdParam))
	}

	id, err := strconv.Atoi(param)
	if err != nil {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", dto.IdParam, err))
	}

	return id, nil
}

func getImageIdParam(r *http.Request) (int, error) {
	param := chi.URLParam(r, dto.ImageIdParam)
	if param == "" {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is required", dto.ImageIdParam))
	}

	id, err := strconv.Atoi(param)
	if err != nil || id <= 0 {
		return 0, pkgErr.NewBadRequest(fmt.Errorf("%s parameter is invalid: %w", dto.ImageIdParam, err))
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

func getUpdateUserSettingsRequest(r *http.Request) (*dto.UpdateUserSettingsRequest, error) {
	req := dto.UpdateUserSettingsRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body: %w", err))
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

func getCreateAgentRequest(r *http.Request) (*dto.CreateAgentRequest, error) {
	req := dto.CreateAgentRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("name is required"))
	}
	return &req, nil
}

func getUpdateAgentRequest(r *http.Request) (*dto.UpdateAgentRequest, error) {
	req := dto.UpdateAgentRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("name is required"))
	}
	return &req, nil
}

func getUpdateWarehouseRequest(r *http.Request) (*dto.UpdateWarehouseRequest, error) {
	req := dto.UpdateWarehouseRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil && err != io.EOF {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("warehouse name must be 1..100 characters"))
	}

	return &dto.UpdateWarehouseRequest{
		Name: name,
	}, nil
}

func getPaginationParams(r *http.Request) (limit int, cursorID int, err error) {
	l, err := getLimitParam(r, limit)
	if err != nil {
		return 0, 0, err
	}

	if l > maxListLimit {
		l = maxListLimit
	}

	limit = l
	cursor, _ := getCursorParam(r, false)
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil {
			return 0, 0, pkgErr.NewBadRequest(fmt.Errorf("invalid cursor parameter"))
		}

		id, err := strconv.Atoi(string(raw))
		if err != nil || id <= 0 {
			return 0, 0, pkgErr.NewBadRequest(fmt.Errorf("invalid cursor value"))
		}

		cursorID = id
	}

	return limit, cursorID, nil
}

func encodeIDCursor(id int) string {
	if id <= 0 {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(id)))
}

func searchHitsToDTO(items []model.SearchHit) []dto.SearchHit {
	res := make([]dto.SearchHit, 0, len(items))
	for _, it := range items {
		attr := it.Attr
		if len(attr) == 0 {
			attr = json.RawMessage(`{}`)
		}
		res = append(res, dto.SearchHit{
			ID:   it.ID,
			Type: it.Type,
			Name: it.Name,
			Attr: attr,
		})
	}
	return res
}

func parseSearchParams(r *http.Request) (string, int, error) {
	q, err := getQueryParam(r, true)
	if err != nil {
		return "", 0, err
	}

	limit := 10
	if rawL := r.URL.Query().Get("l"); rawL != "" {
		parsed, err := strconv.Atoi(rawL)
		if err != nil || parsed <= 0 {
			return "", 0, pkgErr.NewBadRequest(errors.New("invalid query parameter l"))
		}
		limit = parsed
	}
	return q, limit, nil
}
