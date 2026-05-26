package ledger

import (
	"context"

	"github.com/uptrace/bun"

	. "github.com/formancehq/go-libs/v5/pkg/types/collections"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	ledger "github.com/formancehq/ledger/internal"
)

func (store *Store) CommitTransaction(ctx context.Context, tx *ledger.Transaction) error {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) InsertTransaction(ctx context.Context, tx *ledger.Transaction) error {
	_ = "STUB: not implemented"
	return nil
}

// updateTxWithRetrieve try to apply to provided update query and check (if the update return no rows modified), that the row exists
func (store *Store) updateTxWithRetrieve(ctx context.Context, id uint64, query *bun.UpdateQuery) (*ledger.Transaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (store *Store) RevertTransaction(ctx context.Context, id uint64, at time.Time) (tx *ledger.Transaction, modified bool, err error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (store *Store) UpdateTransactionMetadata(ctx context.Context, id uint64, m metadata.Metadata, at time.Time) (tx *ledger.Transaction, modified bool, err error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (store *Store) DeleteTransactionMetadata(ctx context.Context, id uint64, key string, at time.Time) (tx *ledger.Transaction, modified bool, err error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func filterAccountAddressOnTransactions(address string, source, destination bool) string {
	_ = "STUB: not implemented"
	return ""
}

func assetAddressArray(v any) ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

func stringArrayToPostgresArray(values []string) (string, []any) {
	_ = "STUB: not implemented"
	return "", nil
}
