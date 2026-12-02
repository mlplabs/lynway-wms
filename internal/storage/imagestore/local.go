package imagestore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type Store interface {
	Save(ctx context.Context, itemID int, ext string, r io.Reader) (relPath string, err error)
	Delete(ctx context.Context, relPath string) error
	FullPath(relPath string) string
}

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

func (s *LocalStore) Save(_ context.Context, itemID int, ext string, r io.Reader) (string, error) {
	subDir := fmt.Sprintf("items/%d", itemID)
	targetDir := filepath.Join(s.baseDir, subDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", err
	}

	fileName := uuid.NewString() + ext
	relPath := filepath.ToSlash(filepath.Join(subDir, fileName))
	fullPath := filepath.Join(s.baseDir, filepath.FromSlash(relPath))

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

func (s *LocalStore) Delete(_ context.Context, relPath string) error {
	fullPath := s.FullPath(relPath)
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *LocalStore) FullPath(relPath string) string {
	return filepath.Join(s.baseDir, filepath.FromSlash(relPath))
}
