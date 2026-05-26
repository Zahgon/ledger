package system

import (
	"context"
	"sync"

	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

type controllerFacade struct {
	ledgercontroller.Controller
	mu     sync.RWMutex
	ledger ledger.Ledger
}

func (c *controllerFacade) handleState(ctx context.Context, dryRun bool, fn func(ctrl ledgercontroller.Controller) error) error {
	_ = "STUB: not implemented"
	return nil
}

// todo: remove that in a later version

func (c *controllerFacade) CreateTransaction(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.CreateTransaction]) (*ledger.Log, *ledger.CreatedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *controllerFacade) RevertTransaction(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.RevertTransaction]) (*ledger.Log, *ledger.RevertedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *controllerFacade) SaveTransactionMetadata(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.SaveTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *controllerFacade) SaveAccountMetadata(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.SaveAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *controllerFacade) DeleteTransactionMetadata(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.DeleteTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *controllerFacade) DeleteAccountMetadata(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.DeleteAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *controllerFacade) InsertSchema(ctx context.Context, parameters ledgercontroller.Parameters[ledgercontroller.InsertSchema]) (*ledger.Log, *ledger.InsertedSchema, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *controllerFacade) Import(ctx context.Context, stream chan ledger.Log) error {
	_ = "STUB: not implemented"
	return nil
}

// todo: remove that in a later version

var _ ledgercontroller.Controller = (*controllerFacade)(nil)

func newLedgerStateTracker(ctrl ledgercontroller.Controller, ledger ledger.Ledger) ledgercontroller.Controller {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.Controller)
}

func withLock(ctx context.Context, ctrl ledgercontroller.Controller, fn func(ctrl ledgercontroller.Controller, conn bun.IDB) error) error {
	_ = "STUB: not implemented"
	return nil
}
