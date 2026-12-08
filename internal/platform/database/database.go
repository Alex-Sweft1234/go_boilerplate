package database

import (
	"context"
	"database/sql"
	"fmt"

	"boilerplate/internal/config"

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

	pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancel()

	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()

		return nil, fmt.Errorf("connect to postgres: %w", err)
	}

	return db, nil
}
