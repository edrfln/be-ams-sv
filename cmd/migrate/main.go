package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"be-ams-sv/internal/config"
	"be-ams-sv/internal/database"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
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

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return fmt.Errorf("migration driver: %w", err)
	}
	m, err := migrate.NewWithDatabaseInstance("file://migrations", "mysql", driver)
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("run migrations: %w", err)
	}

	log.Println("migrations are up to date")
	return nil
}
