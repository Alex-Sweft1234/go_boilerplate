package migrations

import (
	"embed"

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
