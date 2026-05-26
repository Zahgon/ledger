package ledger

import (
	"context"

	"go.opentelemetry.io/otel/metric"

	ledger "github.com/formancehq/ledger/internal"
)

type logProcessor[INPUT any, OUTPUT ledger.LogPayload] struct {
	deadLockCounter       metric.Int64Counter
	operation             string
	schemaEnforcementMode SchemaEnforcementMode
}

func newLogProcessor[INPUT any, OUTPUT ledger.LogPayload](operation string, deadlockCounter metric.Int64Counter, schemaEnforcementMode SchemaEnforcementMode) *logProcessor[INPUT, OUTPUT] {
	_ = "STUB: not implemented"
	return nil
}

func (lp *logProcessor[INPUT, OUTPUT]) runTx(
	ctx context.Context,
	store Store,
	parameters Parameters[INPUT],
	fn func(ctx context.Context, sqlTX Store, schema *ledger.Schema, parameters Parameters[INPUT]) (*OUTPUT, error),
) (*ledger.Log, *OUTPUT, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (lp *logProcessor[INPUT, OUTPUT]) runLog(
	ctx context.Context,
	store Store,
	parameters Parameters[INPUT],
	fn func(ctx context.Context, sqlTX Store, schema *ledger.Schema, parameters Parameters[INPUT]) (*OUTPUT, error),
) (*ledger.Log, *OUTPUT, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Only allow a missing schema validation if the ledger doesn't have one

func (lp *logProcessor[INPUT, OUTPUT]) forgeLog(
	ctx context.Context,
	store Store,
	parameters Parameters[INPUT],
	fn func(ctx context.Context, store Store, schema *ledger.Schema, parameters Parameters[INPUT]) (*OUTPUT, error),
) (*ledger.Log, *OUTPUT, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (lp *logProcessor[INPUT, OUTPUT]) forgeLogRetry(
	ctx context.Context,
	store Store,
	parameters Parameters[INPUT],
	fn func(ctx context.Context, store Store, schema *ledger.Schema, parameters Parameters[INPUT]) (*OUTPUT, error),
) (*ledger.Log, *OUTPUT, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

// A log with the IK could have been inserted in the meantime, read again the database to retrieve it

func (lp *logProcessor[INPUT, OUTPUT]) fetchLogWithIK(ctx context.Context, store Store, parameters Parameters[INPUT]) (*ledger.Log, *OUTPUT, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// notes(gfyrag): idempotency hash should never be empty in this case, but data from previous
// ledger version does not have this field and it cannot be recomputed
