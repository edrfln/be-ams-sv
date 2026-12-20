package console

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/spf13/cobra"

	"be-ams-sv/internal/config"
	"be-ams-sv/internal/database"
)

func newMigrateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "migrate",
		Short: "Create the database and run pending migrations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runMigrate(cmd.Context())
		},
	}
}

func runMigrate(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	server, err := database.Open(ctx, cfg, "")
	if err != nil {
		return err
	}
	defer server.Close()

	query := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", cfg.DBName)
	if _, err := server.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	db, err := database.Open(ctx, cfg, cfg.DBName)
	if err != nil {
		return err
	}
	defer db.Close()

	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("migration connection: %w", err)
	}
	defer conn.Close()

	if err := allowTiDBMigrations(ctx, conn); err != nil {
		return err
	}

	driver, err := mysql.WithConnection(ctx, conn, &mysql.Config{})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://migration", "mysql", driver)
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Println("migrations are up to date")
	return nil
}

// golang-migrate uses SERIALIZABLE transactions, which TiDB rejects unless this check is off.
func allowTiDBMigrations(ctx context.Context, conn *sql.Conn) error {
	var version string
	if err := conn.QueryRowContext(ctx, "SELECT VERSION()").Scan(&version); err != nil {
		return fmt.Errorf("read database version: %w", err)
	}
	if !strings.Contains(version, "TiDB") {
		return nil
	}
	if _, err := conn.ExecContext(ctx, "SET SESSION tidb_skip_isolation_level_check = 1"); err != nil {
		return fmt.Errorf("configure TiDB session: %w", err)
	}
	return nil
}
