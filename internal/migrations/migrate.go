package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"

	"github.com/pressly/goose/v3"
)

//go:embed sql/*.sql
var embedMigrations embed.FS

const migrationFSRoot = "sql"

func Up(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, `SELECT pg_advisory_lock(78787878)`); err != nil {
		return fmt.Errorf("advisory_lock: %w", err)
	}
	defer db.ExecContext(ctx, `SELECT pg_advisory_unlock(78787878)`)

	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.UpContext(ctx, db, migrationFSRoot)
}

func Version(ctx context.Context, db *sql.DB) (int64, error) {
	goose.SetBaseFS(embedMigrations)
	if err := goose.SetDialect("postgres"); err != nil {
		return 0, err
	}
	ver, err := goose.EnsureDBVersionContext(ctx, db)
	if err != nil {
		return 0, err
	}
	return ver, nil
}
