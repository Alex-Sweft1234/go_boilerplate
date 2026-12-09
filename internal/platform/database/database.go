package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"boilerplate/internal/config"
	"boilerplate/internal/platform/logging"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

func Open(ctx context.Context, cfg config.DB) (*bun.DB, error) {
	connector, err := pgdriver.NewDriver().OpenConnector(cfg.DSN)

	if err != nil {
		return nil, fmt.Errorf("configure postgres: %w", err)
	}

	db := bun.NewDB(sql.OpenDB(connector), pgdialect.New())
	db.SetMaxOpenConns(cfg.MaxOpenConns)

	if cfg.Debug > 0 {
		db = db.WithQueryHook(queryLogger{verbose: cfg.Debug > 1})
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		db.Close()

		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return db, nil
}

type queryLogger struct {
	verbose bool
}

func (queryLogger) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context {
	return ctx
}

func (l queryLogger) AfterQuery(ctx context.Context, event *bun.QueryEvent) {
	if !l.verbose && (event.Err == nil || errors.Is(event.Err, sql.ErrNoRows) || errors.Is(event.Err, sql.ErrTxDone)) {
		return
	}

	status := "ok"

	if event.Err != nil {
		status = "error"
	}

	var pgErr pgdriver.Error

	if errors.As(event.Err, &pgErr) {
		status = pgErr.Field('C')
	}

	// Bun can derive the operation from SQL text when there is no query builder.
	operation := "RAW"

	switch event.IQuery.(type) {
	case nil, *bun.RawQuery:
	default:
		operation = event.Operation()
	}

	durationMS := time.Since(event.StartTime).Seconds() * 1000
	logging.FromContext(ctx).Info("db_query", "operation", operation, "duration_ms", durationMS, "status", status)
}
