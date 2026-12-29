package wms

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) UploadItemImage(ctx context.Context, itemID int, r io.Reader) (dto.ItemImageDTO, error) {
	// Читаем первые 512 байт для точного определения формата файла
	header := make([]byte, 512)
	n, err := io.ReadFull(r, header)
	if err != nil && err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) {
		return dto.ItemImageDTO{}, fmt.Errorf("read image header: %w", err)
	}
	header = header[:n]

	mimeType := http.DetectContentType(header)
	var ext string

	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return dto.ItemImageDTO{}, model.ErrInvalidImageType
	}

	fullReader := io.MultiReader(bytes.NewReader(header), r)
	relPath, err := s.images.SaveItemImage(ctx, itemID, ext, fullReader)
	if err != nil {
		return dto.ItemImageDTO{}, fmt.Errorf("save image file: %w", err)
	}

	img, err := s.whs.AddItemImage(ctx, itemID, relPath, mimeType, s.cfg.MaxItemImages)
	if err != nil {
		_ = s.images.Delete(ctx, relPath)
		return dto.ItemImageDTO{}, err
	}

	return dto.ItemImageDTO{
		ID:        img.ID,
		URL:       fmt.Sprintf("/api/v1/items/%d/images/%d/file", itemID, img.ID),
		SortOrder: img.SortOrder,
	}, nil
}

func (s *Service) GetItemImageFile(ctx context.Context, itemID, imageID int) (rc io.ReadCloser, mimeType string, size int64, err error) {
	img, err := s.whs.GetItemImage(ctx, itemID, imageID)
	if err != nil {
		return nil, "", 0, err
	}

	rc, size, err = s.images.Open(ctx, img.FilePath)
	if err != nil {
		return nil, "", 0, err
	}

	return rc, img.MimeType, size, nil
}

func (s *Service) DeleteItemImage(ctx context.Context, itemID, imageID int) error {
	relPath, err := s.whs.DeleteItemImage(ctx, itemID, imageID)
	if err != nil {
		return err
	}
	return s.images.Delete(ctx, relPath)
}
