package config

import (
	"fmt"
	"time"
)

type RateLimit struct {
	Requests int
	Window   time.Duration
}

type rawRateLimit struct {
	Requests int           `env:"REQUESTS" envDefault:"100"`
	Window   time.Duration `env:"WINDOW" envDefault:"1m"`
}

func (r rawRateLimit) build() (RateLimit, error) {
	if r.Requests <= 0 {
		return RateLimit{}, fmt.Errorf("invalid RATE_LIMIT_REQUESTS: must be positive, got %d", r.Requests)
	}
	if r.Window <= 0 {
		return RateLimit{}, fmt.Errorf("invalid RATE_LIMIT_WINDOW: must be positive, got %s", r.Window)
	}

	return RateLimit{
		Requests: r.Requests,
		Window:   r.Window,
	}, nil
}
