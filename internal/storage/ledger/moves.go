package ledger

import (
	"context"

	ledger "github.com/formancehq/ledger/internal"
)

func (store *Store) InsertMoves(ctx context.Context, moves ...*ledger.Move) error {
	_ = "STUB: not implemented"
	return nil
}
