package config

import (
	"fmt"
	"time"
)

type Auth struct {
	JWTSecret []byte
	TokenTTL  time.Duration
}

type rawAuth struct {
	Secret   string        `env:"SECRET"`
	TokenTTL time.Duration `env:"TTL" envDefault:"24h"`
}

func (r rawAuth) build() (Auth, error) {
	if len(r.Secret) < 32 {
		return Auth{}, fmt.Errorf("JWT_SECRET must be a generated secret of at least 32 bytes")
	}

	if r.TokenTTL < time.Second {
		return Auth{}, fmt.Errorf("invalid JWT_TTL: must be at least 1s, got %s", r.TokenTTL)
	}

	return Auth{JWTSecret: []byte(r.Secret), TokenTTL: r.TokenTTL}, nil
}
