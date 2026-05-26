package driver

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/bucket"
	"github.com/formancehq/ledger/internal/storage/common"
	ledgerstore "github.com/formancehq/ledger/internal/storage/ledger"
	systemstore "github.com/formancehq/ledger/internal/storage/system"
)

var ErrBucketOutdated = errors.New("bucket is outdated, you need to upgrade it before adding a new ledger")

type Driver struct {
	ledgerStoreFactory ledgerstore.Factory
	db                 *bun.DB
	bucketFactory      bucket.Factory
	systemStoreFactory systemstore.StoreFactory
	tracer             trace.Tracer

	migrationRetryPeriod     time.Duration
	parallelBucketMigrations int
}

func (d *Driver) CreateLedger(ctx context.Context, l *ledger.Ledger) (*ledgerstore.Store, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Bring the bucket up to date before inserting the _system.ledgers row.

func (d *Driver) OpenLedger(ctx context.Context, name string) (*ledgerstore.Store, *ledger.Ledger, error) {
	_ = "STUB: not implemented"
	// todo: keep the ledger in cache somewhere to avoid read the ledger at each request, maybe in the factory
	// NOTE: the aloneInBucket flag is now shared per bucket via the Factory,
	// so all stores in the same bucket see updates immediately.
	return nil, nil, nil
}

func (d *Driver) Initialize(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) detectRollbacks(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (d *Driver) UpdateLedgerMetadata(ctx context.Context, name string, m metadata.Metadata) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) DeleteLedgerMetadata(ctx context.Context, name string, key string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) ListLedgers(ctx context.Context, q common.PaginatedQuery[systemstore.ListLedgersQueryPayload]) (*paginate.Cursor[ledger.Ledger], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) GetLedger(ctx context.Context, name string) (*ledger.Ledger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *Driver) UpgradeBucket(ctx context.Context, name string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) UpgradeAllBuckets(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) upgradeBucket(ctx context.Context, logger logging.Logger, bucketName string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *Driver) HasReachMinimalVersion(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func New(
	db *bun.DB,
	ledgerStoreFactory ledgerstore.Factory,
	bucketFactory bucket.Factory,
	systemStoreFactory systemstore.StoreFactory,
	opts ...Option,
) *Driver {
	_ = "STUB: not implemented"
	return nil
}

type Option func(d *Driver)

func WithParallelBucketMigration(p int) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithMigrationRetryPeriod(p time.Duration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithTracer(tracer trace.Tracer) Option { _ = "STUB: not implemented"; return *new(Option) }

var defaultOptions = []Option{
	WithParallelBucketMigration(10),
	WithMigrationRetryPeriod(5 * time.Second),
	WithTracer(noop.Tracer{}),
}
