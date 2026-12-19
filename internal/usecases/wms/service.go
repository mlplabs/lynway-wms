package wms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/mlplabs/lynway-wms/internal/config"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/storage/imagestore"
	authClient "gitlab.com/mlplabs/auth-service/pkg/client"
)

type Service struct {
	cfg          *config.Config
	auth         *authClient.HttpClient
	print        PrintRepository
	whs          repository.PgRepository
	images       imagestore.Store
	carryEnabled bool
}

type ServiceOption func(service *Service)

func WithCarryEnabled(enabled bool) ServiceOption {
	return func(s *Service) {
		s.carryEnabled = enabled
	}
}

func NewService(cfg *config.Config, auth *authClient.HttpClient, whsRepository repository.PgRepository, print PrintRepository,
	images imagestore.Store, opts ...ServiceOption) *Service {
	s := &Service{
		cfg:    cfg,
		auth:   auth,
		whs:    whsRepository,
		print:  print,
		images: images,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Service) ExecuteIdempotent(
	ctx context.Context,
	op func(txRepo repository.PgRepository) (uuid.UUID, error),
) (uuid.UUID, error) {
	rawKey := model.IdempotencyKeyFromContext(ctx)

	// Изолируем ключ по UserID: при auth.mode=none будет "0:<key>", при userID=5 — "5:<key>"
	var scopedKey string
	if rawKey != "" {
		scopedKey = fmt.Sprintf("%d:%s", model.UserIdFromContext(ctx), rawKey)
	}

	var resUUID uuid.UUID

	err := s.whs.WithinTx(ctx, func(txRepo repository.PgRepository) error {
		// Если ключ есть — включаем идемпотентность (lock + проверка/запись inbox)
		if scopedKey != "" {
			if err := txRepo.AcquireLock(ctx, "inbox:"+scopedKey); err != nil {
				return err
			}

			existing, err := txRepo.GetInboxRecord(ctx, scopedKey)
			if err != nil {
				return err
			}

			if existing != nil {
				if err := json.Unmarshal(existing.ResponseBody, &resUUID); err != nil {
					return fmt.Errorf("unmarshal inbox row_id: %w", err)
				}
				return nil
			}
		}

		// Выполняем саму операцию (и с ключом, и без ключа)
		rowID, err := op(txRepo)
		if err != nil {
			return err
		}

		// Сохраняем в operations_inbox только если ключ передан
		if scopedKey != "" {
			body, err := json.Marshal(rowID)
			if err != nil {
				return fmt.Errorf("marshal inbox row_id: %w", err)
			}

			if err := txRepo.SaveInboxRecord(ctx, model.InboxRecord{
				Key:          scopedKey,
				ResponseCode: http.StatusOK,
				ResponseBody: body,
			}); err != nil {
				return err
			}
		}

		resUUID = rowID
		return nil
	})

	return resUUID, err
}

func (s *Service) GetSystemInfo() model.SystemInfo {
	return model.SystemInfo{
		Version:         "v0.0.1-alpha",
		DefaultLang:     s.cfg.DefaultLang,
		DefaultTheme:    s.cfg.DefaultTheme,
		AuthMode:        s.cfg.Auth.Mode,
		RequirePassword: s.cfg.Auth.Mode == "local" && s.cfg.RequirePassword,
		InstanceName:    s.cfg.InstanceName,
		Audience:        s.cfg.Auth.JwtAudience,
		PublicURL:       s.cfg.PublicURL,
		CarryEnabled:    s.carryEnabled,
	}
}
