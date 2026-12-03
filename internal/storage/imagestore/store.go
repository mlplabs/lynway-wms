package imagestore

import (
	"context"
	"io"
)

type Store interface {
	SaveItemImage(ctx context.Context, itemID int, ext string, r io.Reader) (relPath string, err error)
	Delete(ctx context.Context, relPath string) error
	FullPath(relPath string) string
}
