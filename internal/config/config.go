package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/caarlos0/env/v6"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms/cells"
)

const (
	AuthModeNone     = "none"
	AuthModeLocal    = "local"
	AuthModeExternal = "external"

	jwtSecretFileName = "jwt_secret"
)

type (
	Config struct {
		Edition      string
		InstanceName string `env:"INSTANCE_NAME" envDefault:""`
		PublicURL    string `env:"PUBLIC_URL" envDefault:"http://localhost"`
		DefaultLang  string `env:"DEFAULT_LANG" envDefault:"en"`
		DefaultTheme string `env:"DEFAULT_THEME" envDefault:"dark"`
		HTTP         `envPrefix:"HTTP_"`
		Log
		PgDb    `envPrefix:"DB_"`
		Auth    `envPrefix:"AUTH_"`
		Storage struct {
			Mode       string   `env:"MODE" envDefault:"local"` // local | s3
			BaseDir    string   `env:"BASE_DIR" envDefault:"./.data"`
			ImagesPath string   `env:"IMAGES_PATH" envDefault:"/images"`
			S3         S3Config `envPrefix:"S3_"`
		} `envPrefix:"STORAGE_"`
		Whs `envPrefix:"WHS_"`
	}
	Whs struct {
		CellNameTemplate string `env:"CELL_NAME_TEMPLATE" envDefault:"{zone:02}-{section:1}-{passage:02}-{rack:03}-{floor:02}-{number:02}"`
		MaxItemImages    int    `env:"MAX_ITEM_IMAGES" envDefault:"6"`
	}
	S3Config struct {
		Endpoint        string `env:"ENDPOINT"`
		Region          string `env:"REGION" envDefault:"us-east-1"`
		Bucket          string `env:"BUCKET"`
		AccessKeyID     string `env:"ACCESS_KEY_ID"`
		SecretAccessKey string `env:"SECRET_ACCESS_KEY"`
		UseSSL          bool   `env:"USE_SSL" envDefault:"true"`
	}
	HTTP struct {
		Host string `env:"HOST" envDefault:"127.0.0.1"`
		Port string `env:"PORT" envDefault:"8128"`
	}
	PgDb struct {
		PoolMax  int    `env:"POOL_MAX"             envDefault:"3"`
		Host     string `env:"HOST,required"`
		Port     int    `env:"PORT,required"`
		User     string `env:"USERNAME,required"`
		Password string `env:"PASSWORD,required"`
		DB       string `env:"NAME,required"`
	}
	Auth struct {
		Mode            string        `env:"MODE"              envDefault:"local"` // none | local | external (зарезервирован для внешней авторизации)
		JwtSecret       string        `env:"JWT_SECRET"        envDefault:""`      // для local (HS256); при пустом значении генерируется при первом запуске
		JwrKeysBaseUrl  string        `env:"JWT_KEYS_BASE_URL" envDefault:""`      // для внешнего сервиса с публичными ключами (RS256/ES256), если JwtSecret пустой
		RequirePassword bool          `env:"REQUIRE_PASSWORD"  envDefault:"true"`  // использование пароля (только код сотрудника = логин)
		TokenTTL        time.Duration `env:"TOKEN_TTL"         envDefault:"96h"`   // время жизни токена
		JwtAudience     string        `env:"JWT_AUDIENCE"      envDefault:""`      // slug тенанта / префикс поддомена (опционально для saas или self hosed)
	}

	Log struct {
		Level string `env:"LOG_LEVEL" envDefault:"info"`
	}
)

func NewConfig() (*Config, error) {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	switch cfg.Auth.Mode {
	case "", AuthModeNone, AuthModeLocal, AuthModeExternal:
	default:
		return nil, fmt.Errorf("unsupported auth mode %q (allowed: none, local, external)", cfg.Auth.Mode)
	}

	if err := cells.Validate(cfg.CellNameTemplate); err != nil {
		return nil, fmt.Errorf("config error: WHS_CELL_NAME_TEMPLATE: %w", err)
	}

	return &cfg, nil
}

func (cfg *Config) IsAuthDisable() bool {
	return cfg.Auth.Mode == "" || cfg.Auth.Mode == AuthModeNone
}

// EnsureJwtSecret гарантирует наличие секрета для подписи JWT.
// Если AUTH_JWT_SECRET не задан явно, секрет генерируется при первом запуске
// и сохраняется в STORAGE_BASE_DIR/jwt_secret, чтобы переживать перезапуски.
func (cfg *Config) EnsureJwtSecret() error {
	if cfg.IsAuthDisable() || cfg.Auth.JwtSecret != "" {
		return nil
	}

	baseDir := cfg.Storage.BaseDir
	if baseDir == "" {
		baseDir = "./.data"
	}
	secretPath := filepath.Join(baseDir, jwtSecretFileName)

	secret, err := readJwtSecret(secretPath)
	if err == nil {
		cfg.Auth.JwtSecret = secret
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read jwt secret %s: %w", secretPath, err)
	}

	secret, err = generateJwtSecret()
	if err != nil {
		return fmt.Errorf("generate jwt secret: %w", err)
	}

	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return fmt.Errorf("create auth secret dir %s: %w", baseDir, err)
	}

	f, err := os.OpenFile(secretPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			secret, err = readJwtSecret(secretPath)
			if err != nil {
				return fmt.Errorf("read jwt secret %s: %w", secretPath, err)
			}
			cfg.Auth.JwtSecret = secret
			return nil
		}
		return fmt.Errorf("create jwt secret %s: %w", secretPath, err)
	}

	_, writeErr := f.WriteString(secret)
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		_ = os.Remove(secretPath)
		if writeErr != nil {
			return fmt.Errorf("write jwt secret %s: %w", secretPath, writeErr)
		}
		return fmt.Errorf("close jwt secret %s: %w", secretPath, closeErr)
	}

	cfg.Auth.JwtSecret = secret
	return nil
}

func readJwtSecret(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	secret := strings.TrimSpace(string(data))
	if secret == "" {
		return "", fmt.Errorf("empty jwt secret file")
	}

	return secret, nil
}

func generateJwtSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(buf), nil
}
