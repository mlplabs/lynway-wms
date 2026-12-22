package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v6"
	authClient "gitlab.com/mlplabs/auth-service/pkg/client"
)

type (
	Config struct {
		InstanceName     string `env:"INSTANCE_NAME" envDefault:""`
		PublicURL        string `env:"PUBLIC_URL" envDefault:""`
		DefaultLang      string `env:"DEFAULT_LANG" envDefault:"en"`
		DefaultTheme     string `env:"DEFAULT_THEME" envDefault:"light"`
		CellNameTemplate string `env:"CELL_NAME_TEMPLATE" envDefault:"%02d-%02d-%02d-%02d-%02d"`
		HTTP             `envPrefix:"HTTP_"`
		Log
		PgDb    `envPrefix:"DB_"`
		Auth    `envPrefix:"AUTH_"`
		Storage struct {
			Mode       string `env:"MODE" envDefault:"local"`
			BaseDir    string `env:"BASE_DIR" envDefault:"./.data"`
			ImagesPath string `env:"IMAGES_PATH" envDefault:"/images"`
		} `envPrefix:"STORAGE_"`
		AuthClient authClient.Config `envPrefix:"AUTH_CLIENT_"`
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
		Mode            string        `env:"MODE"              envDefault:"local"` // none, local, external
		JwtSecret       string        `env:"JWT_SECRET"        envDefault:"12345"` // в base64 для local или внешнего сервиса с общим секретом (HS256)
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
	return &cfg, nil
}

func (cfg *Config) IsAuthDisable() bool {
	return cfg.Auth.Mode == "" || cfg.Auth.Mode == "none"
}
