package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

const createStudentsTable = `
CREATE TABLE IF NOT EXISTS students (
	id UUID PRIMARY KEY,
	first_name TEXT NOT NULL,
	last_name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
`

func EnsureSchema(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, createStudentsTable); err != nil {
		return fmt.Errorf("ensure students schema: %w", err)
	}
	return nil
}
