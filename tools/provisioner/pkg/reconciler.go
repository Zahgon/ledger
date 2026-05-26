package provisionner

import (
	"context"

	. "github.com/formancehq/go-libs/v5/pkg/types/collections"
	"github.com/formancehq/ledger/pkg/client"
)

type Reconciler struct {
	store        Store
	ledgerClient *client.Formance
}

func (r Reconciler) Reconcile(ctx context.Context, cfg Config) error {
	_ = "STUB: not implemented"
	return nil
}

func (r Reconciler) handleExporters(ctx context.Context, cfg Config, state *State) error {
	_ = "STUB: not implemented"
	return nil
}

func (r Reconciler) handleLedgers(ctx context.Context, cfg Config, state *State) error {
	_ = "STUB: not implemented"
	return nil
}

func NewReconciler(store Store, ledgerClient *client.Formance) *Reconciler {
	_ = "STUB: not implemented"
	return nil
}
