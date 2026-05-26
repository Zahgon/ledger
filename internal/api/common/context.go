package common

import (
	"context"

	"github.com/formancehq/ledger/internal/controller/ledger"
)

type ledgerKey struct{}

var _ledgerKey = ledgerKey{}

func ContextWithLedger(ctx context.Context, ledger ledger.Controller) context.Context {
	_ = "STUB: not implemented"
	return *new(context.Context)
}

func LedgerFromContext(ctx context.Context) ledger.Controller {
	_ = "STUB: not implemented"
	return *new(ledger.Controller)
}
