package config

import (
	"fmt"
	"net"
	"strconv"
	"time"
)

type HTTP struct {
	Addr            string
	ShutdownTimeout time.Duration
}

type rawHTTP struct {
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
}

func (r rawHTTP) build(host string, port int) (HTTP, error) {
	if port < 1 || port > 65535 {
		return HTTP{}, fmt.Errorf("invalid PORT: must be between 1 and 65535, got %d", port)
	}

	if r.ShutdownTimeout <= 0 {
		return HTTP{}, fmt.Errorf("invalid HTTP_SHUTDOWN_TIMEOUT: must be positive, got %s", r.ShutdownTimeout)
	}

	return HTTP{
		Addr:            net.JoinHostPort(host, strconv.Itoa(port)),
		ShutdownTimeout: r.ShutdownTimeout,
	}, nil
}
