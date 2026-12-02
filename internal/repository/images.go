package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func (r *pgRepository) ListItemImages(ctx context.Context, itemID int) ([]model.ItemImage, error) {
	const q = `
		SELECT id, item_id, file_path, mime_type, sort_order, created_at
		FROM public.item_images
		WHERE item_id = $1
		ORDER BY sort_order ASC, id ASC
	`
	rows, err := r.conn.QueryContext(ctx, q, itemID)
	if err != nil {
		return nil, fmt.Errorf("list item images: %w", err)
	}
	defer rows.Close()

	var out []model.ItemImage
	for rows.Next() {
		var img model.ItemImage
		if err := rows.Scan(&img.ID, &img.ItemID, &img.FilePath, &img.MimeType, &img.SortOrder, &img.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan item image: %w", err)
		}
		out = append(out, img)
	}
	return out, rows.Err()
}

func (r *pgRepository) GetItemImage(ctx context.Context, itemID, imageID int) (model.ItemImage, error) {
	const q = `
		SELECT id, item_id, file_path, mime_type, sort_order, created_at
		FROM public.item_images
		WHERE id = $1 AND item_id = $2
	`
	var img model.ItemImage
	err := r.conn.QueryRowContext(ctx, q, imageID, itemID).Scan(
		&img.ID, &img.ItemID, &img.FilePath, &img.MimeType, &img.SortOrder, &img.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ItemImage{}, model.ErrItemImageNotFound
	}
	if err != nil {
		return model.ItemImage{}, fmt.Errorf("get item image: %w", err)
	}
	return img, nil
}

// AddItemImage атомарно проверяет лимит (не более 5 фото) и добавляет запись.
func (r *pgRepository) AddItemImage(ctx context.Context, itemID int, filePath, mimeType string) (model.ItemImage, error) {
	const q = `
		WITH stats AS (
			SELECT COUNT(*) AS cnt, COALESCE(MAX(sort_order), -1) + 1 AS next_order
			FROM public.item_images
			WHERE item_id = $1
		),
		inserted AS (
			INSERT INTO public.item_images (item_id, file_path, mime_type, sort_order)
			SELECT $1, $2, $3, stats.next_order
			FROM stats
			WHERE stats.cnt < $4
			RETURNING id, item_id, file_path, mime_type, sort_order, created_at
		)
		SELECT id, item_id, file_path, mime_type, sort_order, created_at
		FROM inserted
	`
	var img model.ItemImage
	err := r.conn.QueryRowContext(ctx, q, itemID, filePath, mimeType, model.MaxItemImages).Scan(
		&img.ID, &img.ItemID, &img.FilePath, &img.MimeType, &img.SortOrder, &img.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ItemImage{}, model.ErrMaxItemImagesReached
	}
	if err != nil {
		return model.ItemImage{}, fmt.Errorf("insert item image: %w", err)
	}
	return img, nil
}

func (r *pgRepository) DeleteItemImage(ctx context.Context, itemID, imageID int) (string, error) {
	const q = `
		DELETE FROM public.item_images
		WHERE id = $1 AND item_id = $2
		RETURNING file_path
	`
	var filePath string
	err := r.conn.QueryRowContext(ctx, q, imageID, itemID).Scan(&filePath)
	if errors.Is(err, sql.ErrNoRows) {
		return "", model.ErrItemImageNotFound
	}
	if err != nil {
		return "", fmt.Errorf("delete item image: %w", err)
	}
	return filePath, nil
}
