package v1

import (
	"errors"
	"net/http"

	"github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
)

const maxUploadImageSize = 10 << 20 // 10 МБ

// @Summary Загрузить фото товара (максимум 5)
// @Tags items
// @Accept multipart/form-data
// @Produce json
// @Param id path int true "ID товара"
// @Param file formData file true "Изображение (JPEG, PNG, WebP)"
// @Success 201 {object} dto.ItemImageDTO
// @Failure 400 {object} ErrorResponse
// @Router /api/v1/items/{id}/images [post]
func (h *ServiceHandler) uploadItemImage(w http.ResponseWriter, r *http.Request) (any, error) {
	itemID, err := getIdParam(r)
	if err != nil || itemID <= 0 {
		return nil, err
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadImageSize)
	if err := r.ParseMultipartForm(maxUploadImageSize); err != nil {
		return nil, custom.NewBadRequest(errors.New("file too large or invalid multipart form"))
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		return nil, custom.NewBadRequest(errors.New("missing 'file' field"))
	}
	defer file.Close()

	res, err := h.service.UploadItemImage(r.Context(), itemID, file)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrMaxItemImagesReached), errors.Is(err, model.ErrInvalidImageType):
			return nil, custom.NewBadRequest(err)
		default:
			return nil, err
		}
	}

	return res, nil
}

// @Summary Получить файл изображения товара
// @Tags items
// @Produce image/jpeg,image/png,image/webp
// @Param id path int true "ID товара"
// @Param imageId path int true "ID изображения"
// @Success 200 {file} binary
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/items/{id}/images/{imageId}/file [get]
func (h *ServiceHandler) getItemImageFile(w http.ResponseWriter, r *http.Request) error {
	itemID, err := getIdParam(r)
	if err != nil {
		return err
	}

	imageID, err := getImageIdParam(r)
	if err != nil {
		return err
	}

	fullPath, mimeType, err := h.service.GetItemImageFile(r.Context(), itemID, imageID)
	if err != nil {
		if errors.Is(err, model.ErrItemImageNotFound) {
			return custom.NewNotFound("", err)
		}

		return err
	}

	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, fullPath)

	return nil
}

// @Summary Удалить фото товара
// @Tags items
// @Param id path int true "ID товара"
// @Param imageId path int true "ID изображения"
// @Success 204
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/items/{id}/images/{imageId} [delete]
func (h *ServiceHandler) deleteItemImage(w http.ResponseWriter, r *http.Request) error {
	itemID, err := getIdParam(r)
	if err != nil {
		return err
	}

	imageID, err := getImageIdParam(r)
	if err != nil {
		return err
	}

	if err = h.service.DeleteItemImage(r.Context(), itemID, imageID); err != nil {
		if errors.Is(err, model.ErrItemImageNotFound) {
			return custom.NewNotFound("", err)
		}

		return err
	}

	return nil
}
