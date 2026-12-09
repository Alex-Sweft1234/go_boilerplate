package main

import (
	"boilerplate/internal/config"
	"boilerplate/internal/modules/user"
	"boilerplate/internal/platform/database"
	"boilerplate/internal/platform/database/migrations"
	"boilerplate/internal/platform/token"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/migrate"
)

var migrationName = regexp.MustCompile(`^[a-z0-9_-]+$`)

func run(ctx context.Context, args []string) (err error) {
	const usage = "usage: migrate <up|down|status|auto [name]>"

	if len(args) == 0 {
		return errors.New(usage)
	}

	var name string

	switch args[0] {
	case "up", "down", "status":
		if len(args) != 1 {
			return errors.New(usage)
		}
	case "auto":
		if len(args) > 2 {
			return errors.New(usage)
		}

		if len(args) == 2 {
			name = args[1]

			if name != "" && !migrationName.MatchString(name) {
				return fmt.Errorf("invalid migration name %q: use a-z, 0-9, _ and -", name)
			}
		}
	default:
		return errors.New(usage)
	}

	cfg, err := config.LoadDB()

	if err != nil {
		return err
	}

	db, err := database.Open(ctx, cfg)

	if err != nil {
		return err
	}

	defer db.Close()

	migrator := migrate.NewMigrator(db, migrations.Migrations, migrate.WithMarkAppliedOnSuccess(true))

	if args[0] == "auto" {
		// Check before locking so auto leaves an uninitialized database untouched.
		if err := migrations.CheckApplied(ctx, db); err != nil {
			return fmt.Errorf("migrate auto requires an up-to-date database (run make migrate-up): %w", err)
		}
	} else if err := migrator.Init(ctx); err != nil {
		return fmt.Errorf("init migrations: %w", err)
	}

	if args[0] == "status" {
		status, err := migrator.MigrationsWithStatus(ctx)

		if err != nil {
			return err
		}

		log.Printf("applied: %s", status.Applied())
		log.Printf("pending: %s", status.Unapplied())

		return nil
	}

	if err := migrator.Lock(ctx); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}

	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.PingTimeout)
		defer cancel()

		if unlockErr := migrator.Unlock(unlockCtx); unlockErr != nil {
			err = errors.Join(err, fmt.Errorf("unlock migrations: %w", unlockErr))
		}
	}()

	if args[0] == "down" || args[0] == "auto" {
		missing, err := migrator.MissingMigrations(ctx)
		if err != nil {
			return fmt.Errorf("read applied migrations: %w", err)
		}
		if len(missing) > 0 {
			return fmt.Errorf("migrate %s: database contains migrations unknown to this binary: %s", args[0], missing)
		}
	}

	if args[0] == "auto" {
		return auto(ctx, db, name)
	}

	action := migrator.Migrate

	if args[0] == "down" {
		action = migrator.Rollback
	}

	group, err := action(ctx)

	if err != nil {
		return fmt.Errorf("migrate %s: %w", args[0], err)
	}

	log.Printf("migrate %s: %s", args[0], group)

	return nil
}

func auto(ctx context.Context, db *bun.DB, name string) error {
	// Recheck under the migration lock in case the schema changed while acquiring it.
	if err := migrations.CheckApplied(ctx, db); err != nil {
		return err
	}

	models := []any{(*user.User)(nil), (*token.RevokedToken)(nil)}
	managedTables := make([]string, 0, len(models))

	for _, model := range models {
		managedTables = append(managedTables, db.Table(reflect.TypeOf(model).Elem()).Name)
	}

	schemaName := db.Dialect().DefaultSchema()

	// Bun compares all tables in the schema unless they are excluded explicitly.
	var excluded []string

	err := db.NewSelect().TableExpr("information_schema.tables").
		Column("table_name").
		Where("table_schema = ?", schemaName).
		Where("table_type = 'BASE TABLE'").
		Where("table_name NOT IN (?)", bun.List(managedTables)).
		Scan(ctx, &excluded)

	if err != nil {
		return fmt.Errorf("list tables: %w", err)
	}

	escapeLike := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`)

	for i, table := range excluded {
		excluded[i] = escapeLike.Replace(table)
	}

	tempDir, err := os.MkdirTemp(migrations.SourceDir, ".auto-")

	if err != nil {
		return err
	}

	defer os.RemoveAll(tempDir)

	generator, err := migrate.NewAutoMigrator(db,
		migrate.WithModel(models...),
		migrate.WithExcludeTable(excluded...),
		migrate.WithMigrationsDirectoryAuto(tempDir),
	)

	if err != nil {
		return fmt.Errorf("configure auto migrator: %w", err)
	}

	files, err := generator.CreateTxSQLMigrations(ctx)

	if err != nil {
		return err
	}

	if len(files) == 0 {
		log.Println("no schema changes detected")
		return nil
	}

	version, _, _ := strings.Cut(files[0].Name, "_")
	reservation := filepath.Join(migrations.SourceDir, ".auto-"+version+".lock")

	if err := os.Mkdir(reservation, 0o700); err != nil {
		return fmt.Errorf("reserve migration timestamp %s: %w", version, err)
	}

	defer os.Remove(reservation)

	existing, err := filepath.Glob(filepath.Join(migrations.SourceDir, version+"_*.sql"))

	if err != nil {
		return err
	}

	if len(existing) > 0 {
		return fmt.Errorf("migration with timestamp %s already exists; retry in a second", version)
	}

	var created []string

	for _, file := range files {
		base := file.Name

		if name != "" {
			base = strings.Replace(base, "_"+schemaName+"_auto.", "_"+name+".", 1)
		}

		path := filepath.Join(migrations.SourceDir, base)

		// Linking preserves existing files and publishes fully written SQL.
		if err := os.Link(file.Path, path); err != nil {
			for _, published := range created {
				err = errors.Join(err, os.Remove(published))
			}

			return err
		}

		created = append(created, path)
	}

	for _, path := range created {
		log.Printf("created %s", path)
	}

	return nil
}
