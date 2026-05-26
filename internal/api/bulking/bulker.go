package bulking

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

var ErrAtomicParallelConflict = errors.New("atomic and parallel options are mutually exclusive")

type Bulker struct {
	ctrl        ledgercontroller.Controller
	parallelism int
	tracer      trace.Tracer
}

func (b *Bulker) run(ctx context.Context, ctrl ledgercontroller.Controller, schemaVersion string, bulk Bulk, result chan BulkElementResult, continueOnFailure, parallel bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Copy to prevent data race

func (b *Bulker) Run(ctx context.Context, bulk Bulk, result chan BulkElementResult, bulkOptions BulkingOptions) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *Bulker) processElement(ctx context.Context, ctrl ledgercontroller.Controller, schemaVersion string, data BulkElement) (any, uint64, error) {
	_ = "STUB: not implemented"
	return *new(any), 0, nil
}

// todo(next api version): no reason to return only the transaction...

func NewBulker(ctrl ledgercontroller.Controller, options ...BulkerOption) *Bulker {
	_ = "STUB: not implemented"
	return nil
}

type BulkerOption func(bulker *Bulker)

func WithParallelism(v int) BulkerOption { _ = "STUB: not implemented"; return *new(BulkerOption) }

func WithTracer(tracer trace.Tracer) BulkerOption {
	_ = "STUB: not implemented"
	return *new(BulkerOption)
}

var defaultBulkerOptions = []BulkerOption{
	WithTracer(noop.Tracer{}),
	WithParallelism(10),
}

type BulkingOptions struct {
	ContinueOnFailure bool
	Atomic            bool
	Parallel          bool
	SchemaVersion     string
}

func (opts BulkingOptions) Validate() error { _ = "STUB: not implemented"; return nil }

type BulkerFactory interface {
	CreateBulker(ctrl ledgercontroller.Controller) *Bulker
}

type DefaultBulkerFactory struct {
	Options []BulkerOption
}

func (d *DefaultBulkerFactory) CreateBulker(ctrl ledgercontroller.Controller) *Bulker {
	_ = "STUB: not implemented"
	return nil
}

func NewDefaultBulkerFactory(options ...BulkerOption) *DefaultBulkerFactory {
	_ = "STUB: not implemented"
	return nil
}

var _ BulkerFactory = (*DefaultBulkerFactory)(nil)
