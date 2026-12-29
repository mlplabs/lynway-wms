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

func (s *S3Store) SaveItemImage(ctx context.Context, itemID int, ext string, r io.Reader) (string, error) {
	fileName := uuid.NewString() + ext
	// Используем path.Join, так как в S3 разделитель всегда прямой слэш '/'
	relPath := path.Join(fmt.Sprintf("items/%d", itemID), fileName)

	// Size = -1 заставляет minio-go использовать multipart upload для потоков неизвестного размера
	_, err := s.client.PutObject(ctx, s.bucket, relPath, r, -1, minio.PutObjectOptions{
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
		return nil, 0, fmt.Errorf("get s3 object: %w", err)
	}

	// Вызов Stat() обязателен, так как GetObject в minio-go ленивый и не вернет ошибку 404 до первого чтения
	info, err := obj.Stat()
	if err != nil {
		_ = obj.Close()
		return nil, 0, fmt.Errorf("stat s3 object: %w", err)
	}

	return obj, info.Size, nil
}

func (s *S3Store) Delete(ctx context.Context, relPath string) error {
	err := s.client.RemoveObject(ctx, s.bucket, relPath, minio.RemoveObjectOptions{})
	if err != nil {
		var errResp minio.ErrorResponse
		if errors.As(err, &errResp) && errResp.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("remove s3 object: %w", err)
	}
	return nil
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
