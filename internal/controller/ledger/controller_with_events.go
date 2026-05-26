package ledger

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
)

type ControllerWithEvents struct {
	Controller
	ledger   ledger.Ledger
	listener Listener
	atCommit []func()
	parent   *ControllerWithEvents
	hasTx    bool
}

func NewControllerWithEvents(ledger ledger.Ledger, underlying Controller, listener Listener) *ControllerWithEvents {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithEvents) handleEvent(ctx context.Context, fn func()) {
	_ = "STUB: not implemented"
	return
}

func (c *ControllerWithEvents) CreateTransaction(ctx context.Context, parameters Parameters[CreateTransaction]) (*ledger.Log, *ledger.CreatedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithEvents) RevertTransaction(ctx context.Context, parameters Parameters[RevertTransaction]) (*ledger.Log, *ledger.RevertedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithEvents) SaveTransactionMetadata(ctx context.Context, parameters Parameters[SaveTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithEvents) SaveAccountMetadata(ctx context.Context, parameters Parameters[SaveAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithEvents) DeleteTransactionMetadata(ctx context.Context, parameters Parameters[DeleteTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithEvents) DeleteAccountMetadata(ctx context.Context, parameters Parameters[DeleteAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithEvents) InsertSchema(ctx context.Context, parameters Parameters[InsertSchema]) (*ledger.Log, *ledger.InsertedSchema, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithEvents) BeginTX(ctx context.Context, options *sql.TxOptions) (Controller, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return *new(Controller), nil, nil
}

func (c *ControllerWithEvents) LockLedger(ctx context.Context) (Controller, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return *new(Controller), *new(bun.IDB), nil, nil
}

func (c *ControllerWithEvents) Commit(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithEvents) Rollback(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

var _ Controller = (*ControllerWithEvents)(nil)
