package imagestore

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLocalStoreSaveOpenDelete(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}

	const content = "image-bytes"
	relPath, err := store.SaveItemImage(context.Background(), 42, ".jpg", strings.NewReader(content), int64(len(content)))
	if err != nil {
		t.Fatalf("save item image: %v", err)
	}
	if !strings.HasPrefix(relPath, "items/42/") || !strings.HasSuffix(relPath, ".jpg") {
		t.Fatalf("unexpected rel path %q", relPath)
	}

	rc, size, err := store.Open(context.Background(), relPath)
	if err != nil {
		t.Fatalf("open item image: %v", err)
	}
	defer rc.Close()
	if size != int64(len(content)) {
		t.Fatalf("expected size %d, got %d", len(content), size)
	}
	data, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read item image: %v", err)
	}
	if string(data) != content {
		t.Fatalf("unexpected content %q", data)
	}

	if err := store.Delete(context.Background(), relPath); err != nil {
		t.Fatalf("delete item image: %v", err)
	}
	if err := store.Delete(context.Background(), relPath); err != nil {
		t.Fatalf("repeat delete item image: %v", err)
	}

	_, _, err = store.Open(context.Background(), relPath)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestLocalStoreOpenNotFound(t *testing.T) {
	store, err := NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("new local store: %v", err)
	}

	_, _, err = store.Open(context.Background(), "items/1/missing.jpg")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
