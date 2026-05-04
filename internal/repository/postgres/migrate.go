package postgres

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// RunMigrations applies all pending up migrations from the provided filesystem.
func RunMigrations(dbURL string, migrationsFS fs.FS) error {
	m, err := newMigrate(dbURL, migrationsFS)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("postgres: migrate up: %w", err)
	}
	return nil
}

// RollbackMigrations rolls back the last n migrations.
func RollbackMigrations(dbURL string, migrationsFS fs.FS, n int) error {
	m, err := newMigrate(dbURL, migrationsFS)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Steps(-n); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("postgres: migrate down %d: %w", n, err)
	}
	return nil
}

// RollbackAllMigrations rolls back all applied migrations.
func RollbackAllMigrations(dbURL string, migrationsFS fs.FS) error {
	m, err := newMigrate(dbURL, migrationsFS)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("postgres: migrate down all: %w", err)
	}
	return nil
}

func newMigrate(dbURL string, migrationsFS fs.FS) (*migrate.Migrate, error) {
	src, err := iofs.New(migrationsFS, ".")
	if err != nil {
		return nil, fmt.Errorf("postgres: migrate source: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		return nil, fmt.Errorf("postgres: migrate new: %w", err)
	}
	return m, nil
}
