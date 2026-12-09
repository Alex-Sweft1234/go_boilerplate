package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
)

func (a *App) Run() (runErr error) {
	defer func() {
		if err := a.db.Close(); err != nil {
			runErr = errors.Join(runErr, fmt.Errorf("close postgres: %w", err))
		}
	}()

	ln, err := net.Listen("tcp", a.config.Addr)

	if err != nil {
		return fmt.Errorf("start http server: %w", err)
	}

	svr := &http.Server{
		Addr:    a.config.Addr,
		Handler: a.router,

		ReadHeaderTimeout: a.config.ReadHeaderTimeout,
		ReadTimeout:       a.config.ReadTimeout,
		WriteTimeout:      a.config.WriteTimeout,
		IdleTimeout:       a.config.IdleTimeout,

		MaxHeaderBytes: a.config.MaxHeaderBytes,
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

		shutdownCtx, cancel := context.WithTimeout(context.Background(), a.config.ShutdownTimeout)
		defer cancel()

		if err := svr.Shutdown(shutdownCtx); err != nil {
			svr.Close()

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
