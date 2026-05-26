package ledger

import (
	"context"
	"database/sql"
	"sync/atomic"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/metric"
	noopmetrics "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/bucket"
	"github.com/formancehq/ledger/internal/storage/common"
)

type Store struct {
	db     bun.IDB
	bucket bucket.Bucket
	ledger ledger.Ledger

	// aloneInBucket is a shared optimization hint (per bucket) indicating whether
	// this ledger is the only one in its bucket. The pointer is shared across all
	// stores in the same bucket via the Factory, so updating it from any store
	// (e.g. when a new ledger is created) immediately affects all stores.
	aloneInBucket *atomic.Bool

	tracer                             trace.Tracer
	meter                              metric.Meter
	checkBucketSchemaHistogram         metric.Int64Histogram
	checkLedgerSchemaHistogram         metric.Int64Histogram
	updateAccountsMetadataHistogram    metric.Int64Histogram
	deleteAccountMetadataHistogram     metric.Int64Histogram
	upsertAccountsHistogram            metric.Int64Histogram
	getBalancesHistogram               metric.Int64Histogram
	insertLogHistogram                 metric.Int64Histogram
	readLogWithIdempotencyKeyHistogram metric.Int64Histogram
	insertMovesHistogram               metric.Int64Histogram
	insertTransactionHistogram         metric.Int64Histogram
	revertTransactionHistogram         metric.Int64Histogram
	updateTransactionMetadataHistogram metric.Int64Histogram
	deleteTransactionMetadataHistogram metric.Int64Histogram
	updateBalancesHistogram            metric.Int64Histogram
	getVolumesWithBalancesHistogram    metric.Int64Histogram
	beginTXHistogram                   metric.Int64Histogram
	commitTXHistogram                  metric.Int64Histogram
	rollbackTXHistogram                metric.Int64Histogram
}

func (store *Store) Volumes() common.PaginatedResource[
	ledger.VolumesWithBalanceByAssetByAccount,
	ledger.GetVolumesOptions] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) AggregatedVolumes() common.Resource[ledger.AggregatedVolumes, ledger.GetAggregatedVolumesOptions] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) Transactions() common.PaginatedResource[
	ledger.Transaction,
	any] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) Logs() common.PaginatedResource[
	ledger.Log,
	any] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) Accounts() common.PaginatedResource[
	ledger.Account,
	any] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) Schemas() common.PaginatedResource[
	ledger.Schema,
	any] {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) BeginTX(ctx context.Context, options *sql.TxOptions) (*Store, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (store *Store) Commit(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (store *Store) Rollback(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (store *Store) GetLedger() ledger.Ledger {
	_ = "STUB: not implemented"
	return *new(ledger.Ledger)
}

func (store *Store) GetDB() bun.IDB { _ = "STUB: not implemented"; return *new(bun.IDB) }

func (store *Store) GetBucket() bucket.Bucket {
	_ = "STUB: not implemented"
	return *new(bucket.Bucket)
}

func (store *Store) GetPrefixedRelationName(v string) string { _ = "STUB: not implemented"; return "" }

func (store *Store) LockLedger(ctx context.Context) (*Store, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return nil, *new(bun.IDB), nil, nil
}

// xact-scoped advisory locks are released automatically – nothing to do

// newScopedSelect creates a new select query scoped to the current ledger.
// When the ledger is alone in its bucket, we skip the WHERE clause to avoid
// a degraded seq scan plan (selectivity ~100%). Otherwise, we filter by ledger
// name to use the composite index (ledger, id) efficiently.
//
// This relies on aloneInBucket being up to date (shared across the bucket).
func (store *Store) newScopedSelect() *bun.SelectQuery { _ = "STUB: not implemented"; return nil }

func (store *Store) SetAloneInBucket(alone bool) { _ = "STUB: not implemented"; return }

func New(db bun.IDB, bucket bucket.Bucket, l ledger.Ledger, opts ...Option) *Store {
	_ = "STUB: not implemented"
	return nil
}

func (store *Store) HasMinimalVersion(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (store *Store) GetMigrationsInfo(ctx context.Context) ([]migrations.Info, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (store *Store) WithDB(db bun.IDB) *Store { _ = "STUB: not implemented"; return nil }

type Option func(s *Store)

func WithMeter(meter metric.Meter) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithTracer(tracer trace.Tracer) Option { _ = "STUB: not implemented"; return *new(Option) }

var defaultOptions = []Option{
	WithMeter(noopmetrics.Meter{}),
	WithTracer(nooptracer.Tracer{}),
}
