package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"

	"ariga.io/atlas/sql/sqltool"
	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/schema"
	"github.com/matsfxapp/matsfx-backend/ent"
	"github.com/matsfxapp/matsfx-backend/internal/db"
)

var migrationName = regexp.MustCompile(`^[a-z0-9_]+$`)

func main() {
	if err := run(); err != nil {
		slog.Error("migrate failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) != 2 || !migrationName.MatchString(os.Args[1]) {
		return errors.New("usage: go run ./cmd/migrate <name> (lowercase letters, digits and _)")
	}
	name := os.Args[1]

	devURL := os.Getenv("MIGRATE_DEV_URL")
	if devURL == "" {
		return errors.New("MIGRATE_DEV_URL: required")
	}

	dir, err := sqltool.NewGolangMigrateDir("migrations")
	if err != nil {
		return fmt.Errorf("open migrations dir: %w", err)
	}

	ctx := context.Background()
	database, err := db.Open(ctx, devURL)
	if err != nil {
		return fmt.Errorf("connect dev database: %w", err)
	}
	defer database.Close()

	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, database)))
	err = client.Schema.NamedDiff(ctx, name,
		schema.WithDir(dir),
		schema.WithMigrationMode(schema.ModeReplay),
		schema.WithFormatter(sqltool.GolangMigrateFormatter),
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
	)
	if err != nil {
		return fmt.Errorf("diff schema: %w", err)
	}
	return nil
}
