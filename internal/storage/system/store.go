package system

import (
	"context"
	"errors"
	"time"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/common"
)

type Store interface {
	CreateLedger(ctx context.Context, l *ledger.Ledger) error
	DeleteLedgerMetadata(ctx context.Context, name string, key string) error
	UpdateLedgerMetadata(ctx context.Context, name string, m metadata.Metadata) error
	Ledgers() common.PaginatedResource[ledger.Ledger, ListLedgersQueryPayload]
	GetLedger(ctx context.Context, name string) (*ledger.Ledger, error)
	GetDistinctBuckets(ctx context.Context) ([]string, error)
	CountLedgersInBucket(ctx context.Context, bucket string) (int, error)
	DeleteBucket(ctx context.Context, bucket string) error
	RestoreBucket(ctx context.Context, bucket string) error
	GetDeletedBucketsOlderThan(ctx context.Context, olderThan time.Time) ([]string, error)
	HardDeleteBucket(ctx context.Context, bucket string) error

	Migrate(ctx context.Context, options ...migrations.Option) error
	GetMigrator(options ...migrations.Option) *migrations.Migrator
	IsUpToDate(ctx context.Context) (bool, error)
}

const (
	SchemaSystem = "_system"
)

var (
	ErrLedgerAlreadyExists = errors.New("ledger already exists")
)

type DefaultStore struct {
	db     bun.IDB
	tracer trace.Tracer
}

func (d *DefaultStore) IsUpToDate(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (d *DefaultStore) GetDistinctBuckets(ctx context.Context) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) CountLedgersInBucket(ctx context.Context, bucket string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (d *DefaultStore) CreateLedger(ctx context.Context, l *ledger.Ledger) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) UpdateLedgerMetadata(ctx context.Context, name string, m metadata.Metadata) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) DeleteLedgerMetadata(ctx context.Context, name string, key string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) Ledgers() common.PaginatedResource[
	ledger.Ledger,
	ListLedgersQueryPayload] {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) DeleteBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) RestoreBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) GetDeletedBucketsOlderThan(ctx context.Context, olderThan time.Time) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) HardDeleteBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

// Drop the schema (CASCADE will drop all objects in the schema)
// Use bun.Ident to safely escape the schema name - bun.Ident implements fmt.Stringer

// Delete all ledgers from _system.ledgers for this bucket

func (d *DefaultStore) GetLedger(ctx context.Context, name string) (*ledger.Ledger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) Migrate(ctx context.Context, options ...migrations.Option) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) GetMigrator(options ...migrations.Option) *migrations.Migrator {
	_ = "STUB: not implemented"
	return nil
}

func New(db bun.IDB, opts ...Option) *DefaultStore { _ = "STUB: not implemented"; return nil }

type Option func(*DefaultStore)

func WithTracer(tracer trace.Tracer) Option { _ = "STUB: not implemented"; return *new(Option) }

var defaultOptions = []Option{
	WithTracer(noop.Tracer{}),
}

func (d *DefaultStore) ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) CreateExporter(ctx context.Context, exporter ledger.Exporter) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) DeleteExporter(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) GetExporter(ctx context.Context, id string) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) CreatePipeline(ctx context.Context, pipeline ledger.Pipeline) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) UpdatePipeline(ctx context.Context, id string, o map[string]any) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) DeletePipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) ListEnabledPipelines(ctx context.Context) ([]ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (d *DefaultStore) StorePipelineState(ctx context.Context, id string, lastLogID uint64) error {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultStore) UpdateExporter(ctx context.Context, exporter ledger.Exporter) error {
	_ = "STUB: not implemented"
	return nil
}
