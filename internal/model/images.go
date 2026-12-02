package model

import (
	"errors"
	"time"
)

const MaxItemImages = 5

var (
	ErrMaxItemImagesReached = errors.New("maximum 5 images per item allowed")
	ErrItemImageNotFound    = errors.New("item image not found")
	ErrInvalidImageType     = errors.New("unsupported image format (allowed: jpeg, png, webp)")
)

type ItemImage struct {
	ID        int
	ItemID    int
	FilePath  string
	MimeType  string
	SortOrder int
	CreatedAt time.Time
}
