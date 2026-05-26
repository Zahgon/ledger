package ledger

import (
	"context"
	"regexp"

	. "github.com/formancehq/go-libs/v5/pkg/types/collections"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	ledger "github.com/formancehq/ledger/internal"
)

var (
	balanceRegex = regexp.MustCompile(`balance\[(.*)]`)
)

func (store *Store) UpdateAccountsMetadata(ctx context.Context, m map[string]metadata.Metadata, at time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) DeleteAccountMetadata(ctx context.Context, account, key string) error {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) UpsertAccounts(ctx context.Context, accounts ...ledger.AccountWithDefaultMetadata) error {
	_ = "STUB: not implemented"
	return nil
}
