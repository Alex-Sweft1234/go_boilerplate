package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"boilerplate/internal/config"
	"boilerplate/internal/platform/database"
	"boilerplate/internal/platform/database/migrations"

	"github.com/uptrace/bun/migrate"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string) (err error) {
	if len(args) != 1 || (args[0] != "up" && args[0] != "down" && args[0] != "status") {
		return errors.New("usage: migrate <up|down|status>")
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
	if err := migrator.Init(ctx); err != nil {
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
