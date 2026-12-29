package imagestore

import (
	"context"
	"io"
)

type Store interface {
	SaveItemImage(ctx context.Context, itemID int, ext string, r io.Reader) (relPath string, err error)
	Open(ctx context.Context, relPath string) (rc io.ReadCloser, size int64, err error)
	Delete(ctx context.Context, relPath string) error
}
