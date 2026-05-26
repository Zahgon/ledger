package ledger

import (
	"context"

	ledger "github.com/formancehq/ledger/internal"
)

func (store *Store) UpdateVolumes(ctx context.Context, accountVolumes ...ledger.AccountsVolumes) (ledger.PostCommitVolumes, error) {
	_ = "STUB: not implemented"
	return *new(ledger.PostCommitVolumes), nil
}
