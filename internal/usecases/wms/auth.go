package wms

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/config"
	"github.com/mlplabs/lynway-wms/internal/model"
	"golang.org/x/crypto/bcrypt"
)

func (s *Service) GetMe(ctx context.Context, userID int) (*model.Me, error) {
	var me *model.Me
	// При отключенной авторизации userID в контексте равен 0
	if userID == 0 {
		me = &model.Me{
			ID:       0,
			Login:    "operator",
			Name:     "Operator",
			IsActive: true,
		}
	} else {
		user, err := s.whs.GetUserByID(ctx, userID)
		if err != nil {
			return nil, err
		}
		if !user.IsActive {
			return nil, model.ErrUserInactive // или ваша доменная ошибка неактивного пользователя
		}
		me = &model.Me{
			ID:                 user.ID,
			Login:              user.Login,
			Name:               user.Name,
			IsActive:           user.IsActive,
			MustChangePassword: user.MustChangePassword,
		}
	}

	printers, err := s.listPrinters(ctx)
	if err != nil {
		return nil, err
	}
	me.Printers = printers

	settings, err := s.getEffectiveSettings(ctx, userID)
	if err != nil {
		return nil, err
	}
	me.Settings = settings

	return me, nil
}

// Login проверяет учетные данные и выпускает JWT WMS.
// Режим проверки определяется только настройками сервера и не влияет на контракт API.
func (s *Service) Login(ctx context.Context, login, password string) (string, *model.UserInfo, error) {
	if s.cfg.IsAuthDisable() {
		return "", nil, pkgErr.NewBadRequest(fmt.Errorf("authorization is disabled"))
	}

	if s.cfg.Auth.RequirePassword && password == "" {
		return "", nil, pkgErr.NewBadRequest(fmt.Errorf("password is required"))
	}

	var (
		user *model.UserInfo
		err  error
	)

	switch s.cfg.Auth.Mode {
	case config.AuthModeLocal:
		user, err = s.loginLocal(ctx, login, password)
	case config.AuthModeExternal:
		// Внешняя авторизация заложена в контракт, но пока не реализована.
		return "", nil, pkgErr.NewCommonError(
			http.StatusNotImplemented,
			"AUTH_EXTERNAL_NOT_IMPLEMENTED",
			fmt.Errorf("external authentication is not implemented"),
			"external authentication is not implemented",
			"auth",
		)
	default:
		return "", nil, pkgErr.NewBadRequest(fmt.Errorf("unsupported auth mode %q", s.cfg.Auth.Mode))
	}
	if err != nil {
		return "", nil, err
	}

	if !user.IsActive {
		return "", nil, model.ErrUserInactive
	}

	token, err := s.issueToken(user)
	if err != nil {
		return "", nil, fmt.Errorf("issue jwt: %w", err)
	}

	return token, user, nil
}

func (s *Service) loginLocal(ctx context.Context, login, password string) (*model.UserInfo, error) {
	user, err := s.whs.GetUserByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, model.ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, model.ErrUserInactive
	}

	if s.cfg.Auth.RequirePassword {
		if user.PasswordHash == nil || *user.PasswordHash == "" {
			return nil, model.ErrInvalidCredentials
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
			return nil, model.ErrInvalidCredentials
		}
	}

	return user, nil
}

func (s *Service) Verify(_ context.Context, rawToken string) (*model.TokenClaims, error) {
	switch s.cfg.Auth.Mode {
	case "", config.AuthModeNone:
		return nil, fmt.Errorf("authorization is disabled")
	case config.AuthModeLocal:
		// Локальный JWT WMS проверяется ниже.
	case config.AuthModeExternal:
		return nil, fmt.Errorf("external token verification is not implemented")
	default:
		return nil, fmt.Errorf("unsupported auth mode %q", s.cfg.Auth.Mode)
	}

	var opts []jwt.ParserOption
	if s.cfg.Auth.JwtAudience != "" {
		opts = append(opts, jwt.WithAudience(s.cfg.Auth.JwtAudience))
	}

	token, err := jwt.ParseWithClaims(rawToken, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(s.cfg.Auth.JwtSecret), nil
	}, opts...)

	if err != nil || !token.Valid {
		return nil, model.ErrInvalidCredentials
	}

	claims, ok := token.Claims.(*jwt.RegisteredClaims)
	if !ok || claims.Subject == "" {
		return nil, model.ErrInvalidCredentials
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil || userID <= 0 {
		return nil, model.ErrInvalidCredentials
	}

	return &model.TokenClaims{
		LocalUserID: userID,
	}, nil
}

// ChangePassword меняет пароль текущего пользователя и снимает флаг обязательной смены.
func (s *Service) ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error {
	if s.cfg.IsAuthDisable() {
		return pkgErr.NewBadRequest(fmt.Errorf("authorization is disabled"))
	}
	if userID <= 0 {
		return pkgErr.NewBadRequest(fmt.Errorf("user is not authenticated"))
	}
	if newPassword == "" {
		return pkgErr.NewBadRequest(fmt.Errorf("new password is required"))
	}

	user, err := s.whs.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if !user.IsActive {
		return model.ErrUserInactive
	}

	if s.cfg.Auth.RequirePassword && user.PasswordHash != nil && *user.PasswordHash != "" {
		if currentPassword == "" {
			return pkgErr.NewBadRequest(fmt.Errorf("current password is required"))
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(currentPassword)); err != nil {
			return model.ErrInvalidCredentials
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.whs.UpdateUserPassword(ctx, userID, string(hash), model.UserIdPtrFromContext(ctx)); err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	return nil
}

func (s *Service) issueToken(user *model.UserInfo) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(user.ID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.Auth.TokenTTL)),
	}
	if s.cfg.Auth.JwtAudience != "" {
		claims.Audience = jwt.ClaimStrings{s.cfg.Auth.JwtAudience}
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.Auth.JwtSecret))
}
