package database

import (
	"embed"
	"errors"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func newMigrator(databaseURL string) (*migrate.Migrate, error) {
	source, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded migrations: %w", err)
	}
	migrator, err := migrate.NewWithSourceInstance("iofs", source, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open migration database: %w", err)
	}
	return migrator, nil
}

func Migrate(databaseURL string) error {
	return run(databaseURL, func(m *migrate.Migrate) error { return m.Up() })
}

func MigrateDown(databaseURL string) error {
	return run(databaseURL, func(m *migrate.Migrate) error { return m.Down() })
}

func run(databaseURL string, apply func(*migrate.Migrate) error) error {
	migrator, err := newMigrator(databaseURL)
	if err != nil {
		return err
	}
	applyErr := apply(migrator)
	if applyErr != nil && !errors.Is(applyErr, migrate.ErrNoChange) {
		version, dirty, versionErr := migrator.Version()
		_, _ = migrator.Close()
		if versionErr != nil {
			return fmt.Errorf("apply migrations: %w", applyErr)
		}
		return fmt.Errorf("apply migrations (migration version %d, dirty %t): %w", version, dirty, applyErr)
	}
	sourceErr, databaseErr := migrator.Close()
	return errors.Join(sourceErr, databaseErr)
}
