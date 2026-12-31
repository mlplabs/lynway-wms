package wms

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/usecases/imagestore"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) UploadItemImage(ctx context.Context, itemID int, r io.Reader) (dto.ItemImageDTO, error) {
	userID := model.UserIdFromContext(ctx)

	r, size, err := readerWithSize(r)
	if err != nil {
		level := slog.LevelError
		if errors.Is(err, model.ErrImageTooLarge) {
			level = slog.LevelWarn
		}
		slog.Log(ctx, level, "item image upload rejected",
			"operation", "item_image.upload",
			"item_id", itemID,
			"user_id", userID,
			"error", err,
		)
		return dto.ItemImageDTO{}, err
	}

	// Читаем первые 512 байт для точного определения формата файла
	header := make([]byte, 512)
	n, err := io.ReadFull(r, header)
	if err != nil && err != io.EOF && !errors.Is(err, io.ErrUnexpectedEOF) {
		slog.ErrorContext(ctx, "failed to read item image header",
			"operation", "item_image.upload",
			"item_id", itemID,
			"user_id", userID,
			"error", err,
		)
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
		slog.WarnContext(ctx, "item image upload rejected",
			"operation", "item_image.upload",
			"item_id", itemID,
			"user_id", userID,
			"reason", "invalid_type",
			"mime_type", mimeType,
			"size", size,
		)
		return dto.ItemImageDTO{}, model.ErrInvalidImageType
	}

	fullReader := io.MultiReader(bytes.NewReader(header), r)
	relPath, err := s.images.SaveItemImage(ctx, itemID, ext, fullReader, size)
	if err != nil {
		slog.ErrorContext(ctx, "failed to save item image file",
			"operation", "item_image.upload",
			"item_id", itemID,
			"user_id", userID,
			"size", size,
			"error", err,
		)
		return dto.ItemImageDTO{}, fmt.Errorf("save image file: %w", err)
	}

	img, err := s.whs.AddItemImage(ctx, itemID, relPath, mimeType, s.cfg.MaxItemImages)
	if err != nil {
		slog.WarnContext(ctx, "failed to add item image record",
			"operation", "item_image.upload",
			"item_id", itemID,
			"user_id", userID,
			"rel_path", relPath,
			"error", err,
		)
		// Очистка не должна зависеть от отмены контекста запроса
		if cleanupErr := s.images.Delete(context.WithoutCancel(ctx), relPath); cleanupErr != nil {
			slog.ErrorContext(ctx, "failed to cleanup item image file after db error",
				"operation", "item_image.upload",
				"item_id", itemID,
				"user_id", userID,
				"rel_path", relPath,
				"error", cleanupErr,
			)
		}
		return dto.ItemImageDTO{}, err
	}

	return dto.ItemImageDTO{
		ID:        img.ID,
		URL:       fmt.Sprintf("/api/v1/items/%d/images/%d/file", itemID, img.ID),
		SortOrder: img.SortOrder,
	}, nil
}

func (s *Service) GetItemImageFile(ctx context.Context, itemID, imageID int) (rc io.ReadCloser, mimeType string, size int64, err error) {
	userID := model.UserIdFromContext(ctx)

	img, err := s.whs.GetItemImage(ctx, itemID, imageID)
	if err != nil {
		if errors.Is(err, model.ErrItemImageNotFound) {
			slog.WarnContext(ctx, "item image record not found",
				"operation", "item_image.get",
				"item_id", itemID,
				"image_id", imageID,
				"user_id", userID,
				"error", err,
			)
		} else {
			slog.ErrorContext(ctx, "failed to get item image record",
				"operation", "item_image.get",
				"item_id", itemID,
				"image_id", imageID,
				"user_id", userID,
				"error", err,
			)
		}
		return nil, "", 0, err
	}

	rc, size, err = s.images.Open(ctx, img.FilePath)
	if err != nil {
		if errors.Is(err, imagestore.ErrNotFound) {
			slog.WarnContext(ctx, "item image file missing in storage",
				"operation", "item_image.get",
				"item_id", itemID,
				"image_id", imageID,
				"user_id", userID,
				"rel_path", img.FilePath,
				"error", err,
			)
			return nil, "", 0, model.ErrItemImageNotFound
		}
		slog.ErrorContext(ctx, "failed to open item image file",
			"operation", "item_image.get",
			"item_id", itemID,
			"image_id", imageID,
			"user_id", userID,
			"rel_path", img.FilePath,
			"error", err,
		)
		return nil, "", 0, err
	}

	return rc, img.MimeType, size, nil
}

func (s *Service) DeleteItemImage(ctx context.Context, itemID, imageID int) error {
	userID := model.UserIdFromContext(ctx)

	relPath, err := s.whs.DeleteItemImage(ctx, itemID, imageID)
	if err != nil {
		if errors.Is(err, model.ErrItemImageNotFound) {
			slog.WarnContext(ctx, "item image record not found on delete",
				"operation", "item_image.delete",
				"item_id", itemID,
				"image_id", imageID,
				"user_id", userID,
				"error", err,
			)
		} else {
			slog.ErrorContext(ctx, "failed to delete item image record",
				"operation", "item_image.delete",
				"item_id", itemID,
				"image_id", imageID,
				"user_id", userID,
				"error", err,
			)
		}
		return err
	}

	// Очистка не должна зависеть от отмены контекста запроса
	if err := s.images.Delete(context.WithoutCancel(ctx), relPath); err != nil {
		slog.ErrorContext(ctx, "failed to delete item image file from storage",
			"operation", "item_image.delete",
			"item_id", itemID,
			"image_id", imageID,
			"user_id", userID,
			"rel_path", relPath,
			"db_record_deleted", true,
			"error", err,
		)
		return err
	}
	return nil
}

// readerWithSize возвращает поток с известным размером и проверяет лимит.
// Для io.Seeker размер определяется без чтения данных, иначе поток буферизуется
// в пределах лимита.
func readerWithSize(r io.Reader) (io.Reader, int64, error) {
	if seeker, ok := r.(io.Seeker); ok {
		cur, err := seeker.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, 0, fmt.Errorf("determine image size: %w", err)
		}
		end, err := seeker.Seek(0, io.SeekEnd)
		if err != nil {
			return nil, 0, fmt.Errorf("determine image size: %w", err)
		}
		if _, err := seeker.Seek(cur, io.SeekStart); err != nil {
			return nil, 0, fmt.Errorf("determine image size: %w", err)
		}

		size := end - cur
		if size < 0 {
			return nil, 0, fmt.Errorf("determine image size: invalid position")
		}
		if size > model.MaxItemImageSize {
			return nil, 0, model.ErrImageTooLarge
		}
		return r, size, nil
	}

	data, err := io.ReadAll(io.LimitReader(r, model.MaxItemImageSize+1))
	if err != nil {
		return nil, 0, fmt.Errorf("read image: %w", err)
	}
	if len(data) > model.MaxItemImageSize {
		return nil, 0, model.ErrImageTooLarge
	}
	return bytes.NewReader(data), int64(len(data)), nil
}
