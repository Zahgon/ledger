package storage

import (
	"context"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
	"go.uber.org/fx"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
)

type BucketCleanupRunnerConfig struct {
	RetentionPeriod time.Duration
	Schedule        cron.Schedule
}

type BucketCleanupRunner struct {
	stopChannel chan chan struct{}
	logger      logging.Logger
	db          *bun.DB
	cfg         BucketCleanupRunnerConfig
	tracer      trace.Tracer
}

func (r *BucketCleanupRunner) Name() string { _ = "STUB: not implemented"; return "" }

func (r *BucketCleanupRunner) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (r *BucketCleanupRunner) Stop(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (r *BucketCleanupRunner) run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Calculate the cutoff time: buckets deleted before this time should be hard deleted

// Continue with other buckets even if one fails

func (r *BucketCleanupRunner) processBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

// NewBucketCleanupRunner creates a BucketCleanupRunner configured with the provided logger,
// database handle, and configuration, applying any functional options.
//
// The returned runner is ready to be started; provided options override default behavior.
func NewBucketCleanupRunner(logger logging.Logger, db *bun.DB, cfg BucketCleanupRunnerConfig, opts ...BucketCleanupRunnerOption) *BucketCleanupRunner {
	_ = "STUB: not implemented"
	return nil
}

type BucketCleanupRunnerOption func(*BucketCleanupRunner)

// WithBucketCleanupRunnerTracer returns a BucketCleanupRunnerOption that sets the OpenTelemetry tracer used by the BucketCleanupRunner.
func WithBucketCleanupRunnerTracer(tracer trace.Tracer) BucketCleanupRunnerOption {
	_ = "STUB: not implemented"
	return *new(BucketCleanupRunnerOption)
}

var defaultBucketCleanupRunnerOptions = []BucketCleanupRunnerOption{
	WithBucketCleanupRunnerTracer(noop.Tracer{}),
}

// NewBucketCleanupRunnerModule returns an Fx module that provides a configured BucketCleanupRunner
// and registers lifecycle hooks to start it in the background when the application starts and to stop
// it when the application shuts down. The background goroutine will panic if the runner's Run method
// returns an error.
func NewBucketCleanupRunnerModule(cfg BucketCleanupRunnerConfig) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}
