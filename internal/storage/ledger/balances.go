package ledger

import (
	"context"

	ledger "github.com/formancehq/ledger/internal"
)

func (store *Store) GetBalances(ctx context.Context, query BalanceQuery) (ledger.Balances, error) {
	_ = "STUB: not implemented"
	return *new(ledger.Balances), nil
}

// prevent deadlocks by sorting the accountsVolumes slice

// Try to insert volumes with 0 values.
// This way, if the account has a 0 balance at this point, it will be locked as any other accounts.
// It the complete sql transaction fail, the account volumes will not be inserted.

// notes(gfyrag): Keep order, it ensures consistent locking order and limit deadlocks

// Fill empty balances with 0 value
