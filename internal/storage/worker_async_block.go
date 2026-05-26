package storage

import (
	"context"

	"github.com/robfig/cron/v3"
	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/fx"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	ledger "github.com/formancehq/ledger/internal"
)

type AsyncBlockRunnerConfig struct {
	MaxBlockSize int
	Schedule     cron.Schedule
}

type AsyncBlockRunner struct {
	stopChannel chan chan struct{}
	logger      logging.Logger
	db          *bun.DB
	cfg         AsyncBlockRunnerConfig
	tracer      trace.Tracer
}

func (r *AsyncBlockRunner) Name() string { _ = "STUB: not implemented"; return "" }

func (r *AsyncBlockRunner) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (r *AsyncBlockRunner) Stop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (r *AsyncBlockRunner) run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (r *AsyncBlockRunner) processLedger(ctx context.Context, l ledger.Ledger) error {
	_ = "STUB: not implemented"
	return nil
}

func NewAsyncBlockRunner(logger logging.Logger, db *bun.DB, cfg AsyncBlockRunnerConfig, opts ...Option) *AsyncBlockRunner {
	_ = "STUB: not implemented"
	return nil
}

type Option func(*AsyncBlockRunner)

func WithTracer(tracer trace.Tracer) Option { _ = "STUB: not implemented"; return *new(Option) }

var defaultOptions = []Option{
	WithTracer(noop.Tracer{}),
}

func NewAsyncBlockRunnerModule(cfg AsyncBlockRunnerConfig) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}
