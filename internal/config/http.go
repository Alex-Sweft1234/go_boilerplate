package config

import (
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"time"
)

type HTTP struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	MaxHeaderBytes    int
	MaxBodyBytes      int64
	RequestTimeout    time.Duration
	FrontendOrigins   []string
	TrustedProxies    []string
}

type rawHTTP struct {
	ReadHeaderTimeout time.Duration `env:"READ_HEADER_TIMEOUT" envDefault:"5s"`
	ReadTimeout       time.Duration `env:"READ_TIMEOUT" envDefault:"15s"`
	WriteTimeout      time.Duration `env:"WRITE_TIMEOUT" envDefault:"15s"`
	IdleTimeout       time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`
	ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
	MaxHeaderBytes    int           `env:"MAX_HEADER_BYTES" envDefault:"1048576"`
	MaxBodyBytes      int64         `env:"MAX_BODY_BYTES" envDefault:"1048576"`
	RequestTimeout    time.Duration `env:"REQUEST_TIMEOUT" envDefault:"10s"`
	FrontendOrigins   []string      `env:"FRONTEND_ORIGINS"`
	TrustedProxies    []string      `env:"TRUSTED_PROXIES"`
}

func (r rawHTTP) build(host string, port int) (HTTP, error) {
	if port < 1 || port > 65535 {
		return HTTP{}, fmt.Errorf("invalid PORT: must be between 1 and 65535, got %d", port)
	}

	for _, timeout := range []struct {
		name  string
		value time.Duration
	}{
		{"HTTP_READ_HEADER_TIMEOUT", r.ReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", r.ReadTimeout},
		{"HTTP_WRITE_TIMEOUT", r.WriteTimeout},
		{"HTTP_IDLE_TIMEOUT", r.IdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", r.ShutdownTimeout},
		{"HTTP_REQUEST_TIMEOUT", r.RequestTimeout},
	} {
		if timeout.value <= 0 {
			return HTTP{}, fmt.Errorf("invalid %s: must be positive, got %s", timeout.name, timeout.value)
		}
	}

	if r.MaxHeaderBytes <= 0 {
		return HTTP{}, fmt.Errorf("invalid HTTP_MAX_HEADER_BYTES: must be positive, got %d", r.MaxHeaderBytes)
	}

	if r.MaxBodyBytes <= 0 {
		return HTTP{}, fmt.Errorf("invalid HTTP_MAX_BODY_BYTES: must be positive, got %d", r.MaxBodyBytes)
	}

	for i, value := range r.TrustedProxies {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(value))

		if err != nil {
			return HTTP{}, fmt.Errorf("invalid HTTP_TRUSTED_PROXIES: %q must be an IP CIDR", value)
		}

		r.TrustedProxies[i] = prefix.Masked().String()
	}

	return HTTP{
		Addr:              net.JoinHostPort(host, strconv.Itoa(port)),
		ReadHeaderTimeout: r.ReadHeaderTimeout,
		ReadTimeout:       r.ReadTimeout,
		WriteTimeout:      r.WriteTimeout,
		IdleTimeout:       r.IdleTimeout,
		ShutdownTimeout:   r.ShutdownTimeout,
		MaxHeaderBytes:    r.MaxHeaderBytes,
		MaxBodyBytes:      r.MaxBodyBytes,
		RequestTimeout:    r.RequestTimeout,
		FrontendOrigins:   r.FrontendOrigins,
		TrustedProxies:    r.TrustedProxies,
	}, nil
}
