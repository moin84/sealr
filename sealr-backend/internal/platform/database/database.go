// Package database owns transaction mechanics and migration bookkeeping.
package database

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"

	_ "github.com/lib/pq"
)

func Open(path string) (*sql.DB, error) {
	raw, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(raw)) == "" {
		return nil, errors.New("cannot read database configuration")
	}
	db, err := sql.Open("postgres", strings.TrimSpace(string(raw)))
	if err != nil {
		return nil, errors.New("invalid database configuration")
	}
	db.SetMaxOpenConns(12)
	return db, nil
}

func Within(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
