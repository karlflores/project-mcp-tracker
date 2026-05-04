package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"github.com/karlf/project-mcp-tracker/internal/config"
	pgstore "github.com/karlf/project-mcp-tracker/internal/repository/postgres"
	"github.com/karlf/project-mcp-tracker/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "migrate: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	args := os.Args[1:]
	if len(args) == 0 {
		return errors.New("usage: migrate <up|down> [N|-all]")
	}

	switch args[0] {
	case "up":
		if err := pgstore.RunMigrations(cfg.DBURL, migrations.FS); err != nil {
			return err
		}
		fmt.Println("migrations applied")

	case "down":
		if len(args) > 1 && args[1] == "-all" {
			if err := pgstore.RollbackAllMigrations(cfg.DBURL, migrations.FS); err != nil {
				return err
			}
		} else {
			n := 1
			if len(args) > 1 {
				if n, err = strconv.Atoi(args[1]); err != nil {
					return fmt.Errorf("invalid step %q: %w", args[1], err)
				}
			}
			if err := pgstore.RollbackMigrations(cfg.DBURL, migrations.FS, n); err != nil {
				return err
			}
		}
		fmt.Println("migrations rolled back")

	default:
		return fmt.Errorf("unknown command %q: expected up or down", args[0])
	}

	return nil
}
