package ledger

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
)

//nolint:unused
func (store *Store) DumpTables(ctx context.Context, tables ...string) {
	_ = "STUB: not implemented"
	return
}

//nolint:unused
func (store *Store) DumpQuery(ctx context.Context, query *bun.SelectQuery) {
	_ = "STUB: not implemented"
	return
}

//nolint:unused
func (store *Store) DumpRows(rows *sql.Rows) { _ = "STUB: not implemented"; return }
