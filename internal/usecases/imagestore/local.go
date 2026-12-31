package imagestore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type LocalStore struct {
	baseDir string
}

func NewLocalStore(baseDir string) (*LocalStore, error) {
	if baseDir == "" {
		baseDir = "./.data/images"
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("create images dir: %w", err)
	}
	return &LocalStore{baseDir: baseDir}, nil
}

func (s *LocalStore) SaveItemImage(_ context.Context, itemID int, ext string, r io.Reader, _ int64) (string, error) {
	subDir := fmt.Sprintf("items/%d", itemID)
	targetDir := filepath.Join(s.baseDir, subDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", err
	}

	fileName := uuid.NewString() + ext
	relPath := filepath.ToSlash(filepath.Join(subDir, fileName))
	fullPath := s.fullPath(relPath)

	f, err := os.Create(fullPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, r); err != nil {
		_ = os.Remove(fullPath)
		return "", err
	}
	return relPath, nil
}

func (s *LocalStore) Open(_ context.Context, relPath string) (io.ReadCloser, int64, error) {
	f, err := os.Open(s.fullPath(relPath))
	if err != nil {
		return nil, 0, wrapLocalOpenError(err)
	}

	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, 0, wrapLocalOpenError(err)
	}

	return f, info.Size(), nil
}

func wrapLocalOpenError(err error) error {
	if os.IsNotExist(err) {
		return fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	return err
}

func (s *LocalStore) Delete(_ context.Context, relPath string) error {
	if err := os.Remove(s.fullPath(relPath)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStore) fullPath(relPath string) string {
	return filepath.Join(s.baseDir, filepath.FromSlash(relPath))
}
