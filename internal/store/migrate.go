package store

import (
	"context"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations
var migrationFS embed.FS

// Simple runner: usa uma tabela de controle e aplica arquivos em ordem.
func MigrateUp(ctx context.Context, db *pgxpool.Pool) error {
	return runMigrations(ctx, db, true)
}

func MigrateDown(ctx context.Context, db *pgxpool.Pool) error {
	return runMigrations(ctx, db, false)
}

func runMigrations(ctx context.Context, db *pgxpool.Pool, up bool) error {
	if _, err := db.Exec(ctx, `
	  create table if not exists schema_migrations(
	    version text primary key,
	    applied_at timestamptz not null default now()
	  )`); err != nil {
		return err
	}
	// para simplificar, só trata a 001
	upSQL, err := migrationFS.ReadFile("migrations/001_init.up.sql")
	if err != nil { return err }
	downSQL, err := migrationFS.ReadFile("migrations/001_init.down.sql")
	if err != nil { return err }

	var exists bool
	err = db.QueryRow(ctx, `select exists(select 1 from schema_migrations where version='001')`).Scan(&exists)
	if err != nil { return err }

	tx, err := db.Begin(ctx)
	if err != nil { return err }
	defer tx.Rollback(ctx)

	if up && !exists {
		if _, err := tx.Exec(ctx, string(upSQL)); err != nil { return err }
		if _, err := tx.Exec(ctx, `insert into schema_migrations(version) values ('001')`); err != nil { return err }
	} else if !up && exists {
		if _, err := tx.Exec(ctx, string(downSQL)); err != nil { return err }
		if _, err := tx.Exec(ctx, `delete from schema_migrations where version='001'`); err != nil { return err }
	} else {
		// nada a fazer
		return nil
	}

	return tx.Commit(ctx)
}
