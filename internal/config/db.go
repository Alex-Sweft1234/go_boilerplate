package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"
)

type DB struct {
	DSN         string
	PingTimeout time.Duration
}

type rawDB struct {
	Host        string        `env:"HOST,notEmpty" envDefault:"localhost"`
	Port        int           `env:"PORT" envDefault:"5432"`
	User        string        `env:"USER,notEmpty"`
	Password    string        `env:"PASSWORD"`
	Name        string        `env:"NAME,notEmpty"`
	SSLMode     string        `env:"SSLMODE,notEmpty" envDefault:"disable"`
	PingTimeout time.Duration `env:"PING_TIMEOUT" envDefault:"5s"`
}

func (r rawDB) build() (DB, error) {
	if r.Port < 1 || r.Port > 65535 {
		return DB{}, fmt.Errorf("invalid DB_PORT: must be between 1 and 65535, got %d", r.Port)
	}

	if r.PingTimeout <= 0 {
		return DB{}, fmt.Errorf("invalid DB_PING_TIMEOUT: must be positive, got %s", r.PingTimeout)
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
		DSN:         dsn.String(),
		PingTimeout: r.PingTimeout,
	}, nil
}
