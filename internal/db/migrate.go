package db

import (
	"context"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/matsfxapp/matsfx-backend/migrations"
)

func Migrate(ctx context.Context, dsn string) (err error) {
	// migrate closes this db, so it cant be the app pool
	conn, err := Open(ctx, dsn)
	if err != nil {
		return err
	}
	driver, err := pgx.WithInstance(conn, &pgx.Config{})
	if err != nil {
		conn.Close()
		return fmt.Errorf("init migrate driver: %w", err)
	}
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		driver.Close()
		return fmt.Errorf("read migrations: %w", err)
	}
	m, err := migrate.NewWithInstance("iofs", source, "pgx5", driver)
	if err != nil {
		source.Close()
		driver.Close()
		return fmt.Errorf("init migrate: %w", err)
	}
	defer func() {
		sourceErr, driverErr := m.Close()
		if err == nil {
			err = errors.Join(sourceErr, driverErr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
