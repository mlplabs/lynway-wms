package imagestore

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/minio/minio-go/v7"
)

func TestS3StoreSaveItemImageRejectsNegativeSize(t *testing.T) {
	store := &S3Store{}
	_, err := store.SaveItemImage(context.Background(), 1, ".jpg", strings.NewReader(""), -1)
	if err == nil {
		t.Fatal("expected error for negative size")
	}
}

func TestIsS3NotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "value status 404",
			err:  fmt.Errorf("wrap: %w", minio.ErrorResponse{StatusCode: http.StatusNotFound}),
			want: true,
		},
		{
			name: "value code NoSuchKey",
			err:  minio.ErrorResponse{Code: "NoSuchKey"},
			want: true,
		},
		{
			name: "pointer code NoSuchKey",
			err:  fmt.Errorf("wrap: %w", &minio.ErrorResponse{Code: "NoSuchKey"}),
			want: true,
		},
		{
			name: "access denied",
			err:  minio.ErrorResponse{StatusCode: http.StatusForbidden, Code: "AccessDenied"},
			want: false,
		},
		{
			name: "other error",
			err:  context.Canceled,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isS3NotFound(tt.err); got != tt.want {
				t.Fatalf("isS3NotFound() = %v, want %v", got, tt.want)
			}
		})
	}
}
