package logging

import (
	"context"
	"log/slog"
)

type requestLoggerKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	logger := slog.Default().With("request_id", id)

	return context.WithValue(ctx, requestLoggerKey{}, logger)
}

func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(requestLoggerKey{}).(*slog.Logger); ok {
		return logger
	}

	return slog.Default()
}
