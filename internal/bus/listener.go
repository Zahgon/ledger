package bus

import (
	"context"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/formancehq/go-libs/v5/pkg/messaging/publish"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

type LedgerListener struct {
	publisher message.Publisher
}

var _ ledgercontroller.Listener = &LedgerListener{}

func NewLedgerListener(publisher message.Publisher) *LedgerListener {
	_ = "STUB: not implemented"
	return nil
}

func (lis *LedgerListener) InsertedSchema(ctx context.Context, l string, data ledger.Schema) {
	_ = "STUB: not implemented"
	return
}

func (lis *LedgerListener) CommittedTransactions(ctx context.Context, l string, txs ledger.Transaction, accountMetadata ledger.AccountMetadata) {
	_ = "STUB: not implemented"
	return
}

func (lis *LedgerListener) SavedMetadata(ctx context.Context, l string, targetType, targetID string, metadata metadata.Metadata) {
	_ = "STUB: not implemented"
	return
}

func (lis *LedgerListener) RevertedTransaction(ctx context.Context, l string, reverted, revert ledger.Transaction) {
	_ = "STUB: not implemented"
	return
}

func (lis *LedgerListener) DeletedMetadata(ctx context.Context, l string, targetType string, targetID any, key string) {
	_ = "STUB: not implemented"
	return
}

func (lis *LedgerListener) publish(ctx context.Context, topic string, ev publish.EventMessage) {
	_ = "STUB: not implemented"
	return
}
