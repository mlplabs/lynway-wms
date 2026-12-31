package wms

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/mlplabs/lynway-wms/internal/model"
)

func TestReaderWithSizeSeeker(t *testing.T) {
	data := []byte("image-bytes")
	r, size, err := readerWithSize(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("readerWithSize: %v", err)
	}
	if size != int64(len(data)) {
		t.Fatalf("expected size %d, got %d", len(data), size)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("unexpected content %q", got)
	}
}

func TestReaderWithSizeTooLargeSeeker(t *testing.T) {
	data := make([]byte, model.MaxItemImageSize+1)
	_, _, err := readerWithSize(bytes.NewReader(data))
	if !errors.Is(err, model.ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}
}

func TestReaderWithSizeNonSeeker(t *testing.T) {
	data := []byte("image-bytes")
	r, size, err := readerWithSize(io.NopCloser(bytes.NewReader(data)))
	if err != nil {
		t.Fatalf("readerWithSize: %v", err)
	}
	if size != int64(len(data)) {
		t.Fatalf("expected size %d, got %d", len(data), size)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("unexpected content %q", got)
	}
}

func TestReaderWithSizeTooLargeNonSeeker(t *testing.T) {
	data := make([]byte, model.MaxItemImageSize+1)
	_, _, err := readerWithSize(io.NopCloser(bytes.NewReader(data)))
	if !errors.Is(err, model.ErrImageTooLarge) {
		t.Fatalf("expected ErrImageTooLarge, got %v", err)
	}
}
