package config

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	HTTP      HTTP
	DB        DB
	Auth      Auth
	RateLimit RateLimit
}

type rawConfig struct {
	Host string `env:"HOST" envDefault:"localhost"`
	Port int    `env:"PORT" envDefault:"8080"`

	HTTP      rawHTTP      `envPrefix:"HTTP_"`
	DB        rawDB        `envPrefix:"DB_"`
	Auth      rawAuth      `envPrefix:"JWT_"`
	RateLimit rawRateLimit `envPrefix:"RATE_LIMIT_"`
}

func loadDotEnv() error {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("load .env: %w", err)
	}

	return nil
}

func Load() (Config, error) {
	if err := loadDotEnv(); err != nil {
		return Config{}, err
	}

	raw, err := env.ParseAs[rawConfig]()

	if err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}

	return raw.build()
}

func (r rawConfig) build() (Config, error) {
	httpCfg, err := r.HTTP.build(r.Host, r.Port)

	if err != nil {
		return Config{}, err
	}

	dbCfg, err := r.DB.build()

	if err != nil {
		return Config{}, err
	}

	authCfg, err := r.Auth.build()

	if err != nil {
		return Config{}, err
	}

	rateLimitCfg, err := r.RateLimit.build()

	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTP:      httpCfg,
		DB:        dbCfg,
		Auth:      authCfg,
		RateLimit: rateLimitCfg,
	}, nil
}
