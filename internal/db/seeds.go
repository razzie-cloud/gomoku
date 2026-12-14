package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/razzie-cloud/gomoku/internal/puzzle"
)

// Published definitions are immutable. Startup refuses content edits under an
// existing puzzle ID; a correction must use a new edition/ID.
func seed(ctx context.Context, database *sql.DB) error {
	tx, e := database.BeginTx(ctx, nil)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('gomoku-puzzles',0))`); e != nil {
		return e
	}
	for _, p := range puzzle.Definitions() {
		raw, e := json.Marshal(p)
		if e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `INSERT INTO puzzle_definitions(id,definition) VALUES($1,$2) ON CONFLICT DO NOTHING`, p.ID, raw); e != nil {
			return e
		}
		var same bool
		if e = tx.QueryRowContext(ctx, `SELECT definition=$2::jsonb FROM puzzle_definitions WHERE id=$1`, p.ID, raw).Scan(&same); e != nil {
			return e
		}
		if !same {
			return errors.New("published puzzle definition changed")
		}
	}
	return tx.Commit()
}
