package database

import (
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func ConnectMySQL(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping: %w", err)
	}
	return db, nil
}

// RunMigrations applies all pending up-migrations from db/migrations/.
func RunMigrations(dsn string) error {
	return runMigrate(dsn, func(m *migrate.Migrate) error {
		return m.Up()
	})
}

// RollbackMigrations rolls back all applied migrations (target version 0).
func RollbackMigrations(dsn string) error {
	return runMigrate(dsn, func(m *migrate.Migrate) error { return m.Down() })
}

func runMigrate(dsn string, fn func(*migrate.Migrate) error) error {
	m, err := migrate.New("file://db/migrations", "mysql://"+dsn)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer m.Close()
	if err := fn(m); errors.Is(err, migrate.ErrNoChange) {
		return nil
	} else if err != nil {
		return err
	}
	return nil
}
