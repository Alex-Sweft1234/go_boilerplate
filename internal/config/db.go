package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/caarlos0/env/v11"
)

type DB struct {
	DSN          string
	PingTimeout  time.Duration
	Debug        int
	MaxOpenConns int
}

type rawDB struct {
	Host         string        `env:"HOST,notEmpty" envDefault:"localhost"`
	Port         int           `env:"PORT" envDefault:"5432"`
	User         string        `env:"USER,notEmpty"`
	Password     string        `env:"PASSWORD"`
	Name         string        `env:"NAME,notEmpty"`
	SSLMode      string        `env:"SSLMODE,notEmpty" envDefault:"disable"`
	PingTimeout  time.Duration `env:"PING_TIMEOUT" envDefault:"5s"`
	Debug        int           `env:"DEBUG" envDefault:"0"`
	MaxOpenConns int           `env:"MAX_OPEN_CONNS" envDefault:"10"`
}

func (r rawDB) build() (DB, error) {
	if r.Port < 1 || r.Port > 65535 {
		return DB{}, fmt.Errorf("invalid DB_PORT: must be between 1 and 65535, got %d", r.Port)
	}

	if r.PingTimeout <= 0 {
		return DB{}, fmt.Errorf("invalid DB_PING_TIMEOUT: must be positive, got %s", r.PingTimeout)
	}

	if r.Debug < 0 || r.Debug > 2 {
		return DB{}, fmt.Errorf("invalid DB_DEBUG: must be 0, 1 or 2, got %d", r.Debug)
	}

	if r.MaxOpenConns <= 0 {
		return DB{}, fmt.Errorf("invalid DB_MAX_OPEN_CONNS: must be positive, got %d", r.MaxOpenConns)
	}

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(r.User, r.Password),
		Host:     net.JoinHostPort(r.Host, strconv.Itoa(r.Port)),
		Path:     "/" + r.Name,
		RawQuery: url.Values{"sslmode": {r.SSLMode}}.Encode(),
	}

	if _, err := url.Parse(dsn.Redacted()); err != nil {
		return DB{}, fmt.Errorf("invalid DB_HOST")
	}

	return DB{
		DSN:          dsn.String(),
		PingTimeout:  r.PingTimeout,
		Debug:        r.Debug,
		MaxOpenConns: r.MaxOpenConns,
	}, nil
}

// LoadDB reads database settings independently of API settings.
func LoadDB() (DB, error) {
	if err := loadDotEnv(); err != nil {
		return DB{}, err
	}

	raw, err := env.ParseAs[struct {
		DB rawDB `envPrefix:"DB_"`
	}]()

	if err != nil {
		return DB{}, fmt.Errorf("parse database environment: %w", err)
	}

	return raw.DB.build()
}
