package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"
)

const addr = "localhost:8080"
const shutdownTimeout = 30 * time.Second

func (a *App) Run() error {
	ln, err := net.Listen("tcp", addr)

	if err != nil {
		return fmt.Errorf("start http server: %w", err)
	}

	svr := &http.Server{
		Addr:    addr,
		Handler: a.router,
	}

	svrErrCh := make(chan error, 1)

	go func() {
		err := svr.Serve(ln)

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			svrErrCh <- fmt.Errorf("server: %w", err)

			return
		}

		svrErrCh <- nil
	}()

	log.Printf("server listening on %s", listenURL(ln.Addr()))

	select {
	case err := <-svrErrCh:
		return err

	case <-a.context.Done():
		log.Println("shutting down server...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := svr.Shutdown(shutdownCtx); err != nil {
			_ = svr.Close()

			return fmt.Errorf("graceful shutdown: %w", err)
		}

		return <-svrErrCh
	}
}

func listenURL(addr net.Addr) string {
	tcp, ok := addr.(*net.TCPAddr)

	if !ok {
		return addr.String()
	}

	host := "localhost"

	if len(tcp.IP) > 0 && !tcp.IP.IsUnspecified() {
		host = tcp.IP.String()
	}

	return "http://" + net.JoinHostPort(host, strconv.Itoa(tcp.Port))
}
