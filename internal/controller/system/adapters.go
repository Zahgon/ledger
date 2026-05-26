package system

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
	"github.com/formancehq/ledger/internal/storage/common"
	"github.com/formancehq/ledger/internal/storage/driver"
	ledgerstore "github.com/formancehq/ledger/internal/storage/ledger"
)

type DefaultStorageDriverAdapter struct {
	*driver.Driver
	store Store
}

func (d *DefaultStorageDriverAdapter) OpenLedger(ctx context.Context, name string) (ledgercontroller.Store, *ledger.Ledger, error) {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.Store), nil, nil
}

func (d *DefaultStorageDriverAdapter) CreateLedger(ctx context.Context, l *ledger.Ledger) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStorageDriverAdapter) GetSystemStore() Store {
	_ = "STUB: not implemented"
	return *new(Store)
}

func NewControllerStorageDriverAdapter(d *driver.Driver, systemStore Store) *DefaultStorageDriverAdapter {
	_ = "STUB: not implemented"
	return nil
}

var _ Driver = (*DefaultStorageDriverAdapter)(nil)

type DefaultStoreAdapter struct {
	*ledgerstore.Store
}

func (d *DefaultStoreAdapter) IsUpToDate(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (d *DefaultStoreAdapter) BeginTX(ctx context.Context, opts *sql.TxOptions) (ledgercontroller.Store, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.Store), nil, nil
}

func (d *DefaultStoreAdapter) Commit(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStoreAdapter) Rollback(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStoreAdapter) AggregatedBalances() common.Resource[ledger.AggregatedVolumes, ledger.GetAggregatedVolumesOptions] {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStoreAdapter) LockLedger(ctx context.Context) (ledgercontroller.Store, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.Store), *new(bun.IDB), nil, nil
}

func NewDefaultStoreAdapter(store *ledgerstore.Store) *DefaultStoreAdapter {
	_ = "STUB: not implemented"
	return nil
}

var _ ledgercontroller.Store = (*DefaultStoreAdapter)(nil)
