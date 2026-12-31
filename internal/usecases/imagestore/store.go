package imagestore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"

	"github.com/mlplabs/lynway-wms/internal/config"
)

const (
	StorageModeLocal = "local"
	StorageModeS3    = "s3"
)

// ErrNotFound возвращается хранилищем, если объект изображения отсутствует.
var ErrNotFound = errors.New("image object not found")

type Store interface {
	SaveItemImage(ctx context.Context, itemID int, ext string, r io.Reader, size int64) (relPath string, err error)
	Open(ctx context.Context, relPath string) (rc io.ReadCloser, size int64, err error)
	Delete(ctx context.Context, relPath string) error
}

func NewFromConfig(ctx context.Context, cfg *config.Config) (Store, error) {
	switch cfg.Storage.Mode {
	case "", StorageModeLocal:
		return NewLocalStore(filepath.Join(cfg.Storage.BaseDir, cfg.Storage.ImagesPath))
	case StorageModeS3:
		return NewS3Store(ctx, cfg.Storage.S3)
	default:
		return nil, fmt.Errorf("unsupported storage mode: %s", cfg.Storage.Mode)
	}
}
