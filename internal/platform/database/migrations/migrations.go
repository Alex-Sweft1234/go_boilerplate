package migrations

import (
	"context"
	"embed"
	"fmt"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

const SourceDir = "internal/platform/database/migrations"

//go:embed *.sql
var files embed.FS

var Migrations = migrate.NewMigrations()

func init() {
	if err := Migrations.Discover(files); err != nil {
		panic(err)
	}
}

// CheckApplied verifies that all migrations embedded in this binary are applied.
func CheckApplied(ctx context.Context, db *bun.DB) error {
	status, err := migrate.NewMigrator(db, Migrations).MigrationsWithStatus(ctx)
	if err != nil {
		return fmt.Errorf("read migration status: %w", err)
	}

	if pending := status.Unapplied(); len(pending) > 0 {
		return fmt.Errorf("unapplied migrations: %s", pending)
	}

	return nil
}
