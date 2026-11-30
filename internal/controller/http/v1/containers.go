package v1

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// createContainer
// @Tags Storage
// @Summary создание нового контейнера (виртуального или под печать этикетки)
// @Description Создает корневой контейнер (`parent_id = 0`) «в воздухе» (без привязки к ячейке). Если `name` не передан, генерируется имя `Контейнер #{id}`.
// @Router /api/v1/containers [post]
// @Param request body dto.CreateContainerRequest false "параметры контейнера"
// @Success 200 {object} wrapper.Data{data=dto.CreateContainerResponse} "созданный контейнер"
func (h *ServiceHandler) createContainer(w http.ResponseWriter, r *http.Request) (any, error) {
	req := dto.CreateContainerRequest{}
	if r.Body != nil {
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil && err != io.EOF {
			return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid request body, %w", err))
		}
	}

	res, err := h.service.CreateContainer(r.Context(), &req)
	if err != nil {
		return nil, err
	}

	return res, nil
}
