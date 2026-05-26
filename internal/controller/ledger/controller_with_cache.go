package ledger

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
)

type ControllerWithCache struct {
	registry *StateRegistry
	ledger   ledger.Ledger
	Controller
}

func (c *ControllerWithCache) IsDatabaseUpToDate(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (c *ControllerWithCache) BeginTX(ctx context.Context, options *sql.TxOptions) (Controller, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return *new(Controller), nil, nil
}

func (c *ControllerWithCache) LockLedger(ctx context.Context) (Controller, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return *new(Controller), *new(bun.IDB), nil, nil
}

func NewControllerWithCache(ledger ledger.Ledger, underlying Controller, registry *StateRegistry) *ControllerWithCache {
	_ = "STUB: not implemented"
	return nil
}
