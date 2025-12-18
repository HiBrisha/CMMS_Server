package db

import (
	"context"
	"database/sql"
)

func StreamQuery(db *sql.DB, query string, args ...any) (*sql.Rows, error) {
	ctx := context.Background()
	return db.QueryContext(ctx, query, args...)
}
