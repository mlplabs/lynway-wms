package imagestore

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/mlplabs/lynway-wms/internal/config"
)

type S3Store struct {
	client *minio.Client
	bucket string
}

func NewS3Store(ctx context.Context, cfg config.S3Config) (*S3Store, error) {
	if cfg.Endpoint == "" || cfg.Bucket == "" {
		return nil, fmt.Errorf("s3 endpoint and bucket are required")
	}

	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("init minio client: %w", err)
	}

	exists, err := client.BucketExists(ctx, cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("check s3 bucket %s: %w", cfg.Bucket, err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{Region: cfg.Region}); err != nil {
			return nil, fmt.Errorf("create s3 bucket %s: %w", cfg.Bucket, err)
		}
	}

	return &S3Store{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func (s *S3Store) SaveItemImage(ctx context.Context, itemID int, ext string, r io.Reader, size int64) (string, error) {
	if size < 0 {
		return "", fmt.Errorf("invalid image size: %d", size)
	}

	fileName := uuid.NewString() + ext
	// Используем path.Join, так как в S3 разделитель всегда прямой слэш '/'
	relPath := path.Join(fmt.Sprintf("items/%d", itemID), fileName)

	// Передаём точный размер: при size < 0 minio-go выделяет буфер под часть
	// исходя из максимального размера объекта (~528 МиБ) и уходит в multipart.
	_, err := s.client.PutObject(ctx, s.bucket, relPath, r, size, minio.PutObjectOptions{
		ContentType: contentTypeByExt(ext),
	})
	if err != nil {
		return "", fmt.Errorf("put s3 object: %w", err)
	}

	return relPath, nil
}

func (s *S3Store) Open(ctx context.Context, relPath string) (io.ReadCloser, int64, error) {
	obj, err := s.client.GetObject(ctx, s.bucket, relPath, minio.GetObjectOptions{})
	if err != nil {
		if isS3NotFound(err) {
			return nil, 0, fmt.Errorf("%w: %w", ErrNotFound, err)
		}
		return nil, 0, fmt.Errorf("get s3 object: %w", err)
	}

	// Вызов Stat() обязателен, так как GetObject в minio-go ленивый и не вернет ошибку 404 до первого чтения
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		if isS3NotFound(err) {
			return nil, 0, fmt.Errorf("%w: %w", ErrNotFound, err)
		}
		return nil, 0, fmt.Errorf("stat s3 object: %w", err)
	}

	return obj, info.Size, nil
}

func (s *S3Store) Delete(ctx context.Context, relPath string) error {
	// S3 DeleteObject идемпотентен: для отсутствующего объекта возвращается 204,
	// поэтому отдельная обработка 404 не требуется.
	if err := s.client.RemoveObject(ctx, s.bucket, relPath, minio.RemoveObjectOptions{}); err != nil {
		return fmt.Errorf("remove s3 object: %w", err)
	}
	return nil
}

func isS3NotFound(err error) bool {
	var errResp minio.ErrorResponse
	if errors.As(err, &errResp) && isS3NotFoundResponse(errResp) {
		return true
	}
	var errRespPtr *minio.ErrorResponse
	if errors.As(err, &errRespPtr) && errRespPtr != nil && isS3NotFoundResponse(*errRespPtr) {
		return true
	}
	return false
}

func isS3NotFoundResponse(resp minio.ErrorResponse) bool {
	if resp.StatusCode == http.StatusNotFound {
		return true
	}
	switch resp.Code {
	case "NoSuchKey", "NoSuchObject", "NotFound":
		return true
	default:
		return false
	}
}

func contentTypeByExt(ext string) string {
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}
