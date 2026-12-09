package config

import (
	"fmt"
	"time"
)

type RateLimit struct {
	Requests       int
	LoginIP        int
	LoginEmail     int
	RegistrationIP int
	Window         time.Duration
}

type rawRateLimit struct {
	Requests       int           `env:"REQUESTS" envDefault:"100"`
	LoginIP        int           `env:"LOGIN_IP" envDefault:"20"`
	LoginEmail     int           `env:"LOGIN_EMAIL" envDefault:"5"`
	RegistrationIP int           `env:"REGISTRATION_IP" envDefault:"5"`
	Window         time.Duration `env:"WINDOW" envDefault:"1m"`
}

func (r rawRateLimit) build() (RateLimit, error) {
	for _, limit := range []struct {
		name  string
		value int
	}{
		{"RATE_LIMIT_REQUESTS", r.Requests},
		{"RATE_LIMIT_LOGIN_IP", r.LoginIP},
		{"RATE_LIMIT_LOGIN_EMAIL", r.LoginEmail},
		{"RATE_LIMIT_REGISTRATION_IP", r.RegistrationIP},
	} {
		if limit.value <= 0 {
			return RateLimit{}, fmt.Errorf("invalid %s: must be positive, got %d", limit.name, limit.value)
		}
	}

	if r.Window <= 0 {
		return RateLimit{}, fmt.Errorf("invalid RATE_LIMIT_WINDOW: must be positive, got %s", r.Window)
	}

	return RateLimit{
		Requests:       r.Requests,
		LoginIP:        r.LoginIP,
		LoginEmail:     r.LoginEmail,
		RegistrationIP: r.RegistrationIP,
		Window:         r.Window,
	}, nil
}
