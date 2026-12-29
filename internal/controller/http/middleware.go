package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	httpErr "github.com/mlplabs/common-go-pkg/pkg/http/errors"
	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/config"
	"github.com/mlplabs/lynway-wms/internal/model"
)

const (
	idempotencyKey   = "Idempotency-Key"
	authorizationKey = "Authorization"
)

type AccessTokenKey struct{}
type AgentKey struct{}

// AgentTokenVerifier проверяет токен агента (без JWT).
type AgentTokenVerifier interface {
	VerifyAgentToken(ctx context.Context, token string) (*model.Agent, error)
}

// AgentFromContext возвращает агента, аутентифицированного по токену.
func AgentFromContext(ctx context.Context) *model.Agent {
	if v, ok := ctx.Value(AgentKey{}).(*model.Agent); ok {
		return v
	}
	return nil
}

// Language упрощенный вариант определения запрашиваемого языка
// использует первый из списка
// не определяет вес
// https://developer.mozilla.org/ru/docs/Web/HTTP/Reference/Headers/Accept-Language
func Language(h http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		langVal := "ru-RU"
		al := r.Header.Get("Accept-Language")

		split := strings.Split(al, ",")
		if len(split) > 0 {
			switch split[0] {
			case "en-US", "en-GB", "en":
				langVal = "en-US"
			case "ru", "ru-RU":
				langVal = "ru-RU"
			}
		}
		ctx := context.WithValue(r.Context(), "language", langVal)
		h.ServeHTTP(w, r.WithContext(ctx))
	}

	return http.HandlerFunc(fn)
}

func APIKeyValidate(apiKeys map[string]struct{}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-Access-Token")
			if key == "" {
				httpErr.SetError(w, r, pkgErr.NewBadRequest(errors.New("missing X-Access-Token")))
				return
			}

			_, ok := apiKeys[key]
			if !ok {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(errors.New("invalid X-Access-Token")))
				return
			}

			ctx := context.WithValue(r.Context(), AccessTokenKey{}, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AgentTokenValidate проверяет токен агента в заголовке X-Access-Token.
// Агенты работают по собственным токенам, без JWT.
func AgentTokenValidate(verifier AgentTokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := strings.TrimSpace(r.Header.Get("X-Access-Token"))
			if key == "" {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(errors.New("missing X-Access-Token")))
				return
			}
			if verifier == nil {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(errors.New("agent token verifier is not configured")))
				return
			}

			agent, err := verifier.VerifyAgentToken(r.Context(), key)
			if err != nil || agent == nil {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(errors.New("invalid X-Access-Token")))
				return
			}

			ctx := context.WithValue(r.Context(), AccessTokenKey{}, key)
			ctx = context.WithValue(ctx, AgentKey{}, agent)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireIdempotencyKey() func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get(idempotencyKey)
			if key == "" {
				httpErr.SetError(w, r, pkgErr.NewBadRequest(fmt.Errorf("missing %s header", idempotencyKey)))
				return
			}

			ctx := model.WithIdempotencyKey(r.Context(), key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// TokenVerifier проверяет подпись и срок действия JWT WMS.
type TokenVerifier interface {
	Verify(ctx context.Context, rawToken string) (*model.TokenClaims, error)
}

func Auth(cfg *config.Config, Verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Zero-Config режим: пропускаем всех с UserID = 0 (NULL в БД)
			if cfg.IsAuthDisable() {
				next.ServeHTTP(w, r)
				return
			}

			// 2. Извлекаем Bearer-токен из заголовка Authorization
			rawToken, err := extractBearerToken(r.Header.Get(authorizationKey))
			if err != nil {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(fmt.Errorf("invalid authorization header: %w", err)))
				return
			}

			if Verifier == nil {
				http.Error(w, "auth verifier is not configured", http.StatusNotImplemented)
				return
			}

			// 3. Валидируем JWT и получаем локальный users.id
			claims, err := Verifier.Verify(r.Context(), rawToken)
			if err != nil {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(fmt.Errorf("invalid or expired token")))
				return
			}

			if claims.LocalUserID <= 0 {
				httpErr.SetError(w, r, pkgErr.NewUnauthorized(fmt.Errorf("invalid user identity in token")))
				return
			}

			// 4. Кладем единый int UserID в контекст
			ctx := model.WithUserID(r.Context(), claims.LocalUserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractBearerToken(header string) (string, error) {
	if header == "" {
		return "", fmt.Errorf("missing authorization header")
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("invalid authorization header format")
	}

	return strings.TrimSpace(parts[1]), nil
}
