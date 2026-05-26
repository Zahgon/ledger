package system

import (
	"context"

	"go.opentelemetry.io/otel/metric"
	noopmetrics "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
	"github.com/formancehq/ledger/internal/storage/common"
	systemstore "github.com/formancehq/ledger/internal/storage/system"
)

type ReplicationBackend interface {
	ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error)
	CreateExporter(ctx context.Context, configuration ledger.ExporterConfiguration) (*ledger.Exporter, error)
	UpdateExporter(ctx context.Context, id string, configuration ledger.ExporterConfiguration) error
	DeleteExporter(ctx context.Context, id string) error
	GetExporter(ctx context.Context, id string) (*ledger.Exporter, error)

	ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error)
	GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error)
	CreatePipeline(ctx context.Context, pipelineConfiguration ledger.PipelineConfiguration) (*ledger.Pipeline, error)
	DeletePipeline(ctx context.Context, id string) error
	StartPipeline(ctx context.Context, id string) error
	ResetPipeline(ctx context.Context, id string) error
	StopPipeline(ctx context.Context, id string) error
}

type Controller interface {
	ReplicationBackend
	GetLedgerController(ctx context.Context, name string) (ledgercontroller.Controller, error)
	GetLedger(ctx context.Context, name string) (*ledger.Ledger, error)
	ListLedgers(ctx context.Context, query common.PaginatedQuery[systemstore.ListLedgersQueryPayload]) (*paginate.Cursor[ledger.Ledger], error)
	// CreateLedger can return following errors:
	//  * ErrLedgerAlreadyExists
	//  * ledger.ErrInvalidLedgerName
	// It create the ledger in system store and the underlying storage
	CreateLedger(ctx context.Context, name string, configuration ledger.Configuration) error
	UpdateLedgerMetadata(ctx context.Context, name string, m map[string]string) error
	DeleteLedgerMetadata(ctx context.Context, param string, key string) error
	DeleteBucket(ctx context.Context, bucket string) error
	RestoreBucket(ctx context.Context, bucket string) error

	GetSchemaEnforcementMode(ctx context.Context) ledgercontroller.SchemaEnforcementMode
}

type DefaultController struct {
	driver   Driver
	listener ledgercontroller.Listener
	// The numscript runtime used by default
	defaultParser ledgercontroller.NumscriptParser
	// The numscript runtime used when the "machine" runtime option is passed
	machineParser ledgercontroller.NumscriptParser
	// The numscript runtime used when the "interpreter" runtime option is passed
	interpreterParser          ledgercontroller.NumscriptParser
	registry                   *ledgercontroller.StateRegistry
	databaseRetryConfiguration DatabaseRetryConfiguration
	replicationBackend         ReplicationBackend

	tracerProvider trace.TracerProvider
	meterProvider  metric.MeterProvider
	enableFeatures bool

	schemaEnforcementMode ledgercontroller.SchemaEnforcementMode
}

func (ctrl *DefaultController) ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// CreateExporter can return following errors:
// * ErrInvalidDriverConfiguration
func (ctrl *DefaultController) CreateExporter(ctx context.Context, configuration ledger.ExporterConfiguration) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// UpdateExporter can return following errors:
// * ErrInvalidDriverConfiguration
// * ErrExporterNotFound
func (ctrl *DefaultController) UpdateExporter(ctx context.Context, id string, configuration ledger.ExporterConfiguration) error {
	_ = "STUB: not implemented"
	return nil
}

// DeleteExporter can return following errors:
// ErrExporterNotFound
func (ctrl *DefaultController) DeleteExporter(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

// GetExporter can return following errors:
// ErrExporterNotFound
func (ctrl *DefaultController) GetExporter(ctx context.Context, id string) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) CreatePipeline(ctx context.Context, pipelineConfiguration ledger.PipelineConfiguration) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) DeletePipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) StartPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) ResetPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) StopPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) GetLedgerController(ctx context.Context, name string) (ledgercontroller.Controller, error) {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.Controller), nil
}

// Add too many client error handling

// Add cache regarding database state

// Add traces

// Add events listener

func (ctrl *DefaultController) CreateLedger(ctx context.Context, name string, configuration ledger.Configuration) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) GetLedger(ctx context.Context, name string) (*ledger.Ledger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) ListLedgers(ctx context.Context, query common.PaginatedQuery[systemstore.ListLedgersQueryPayload]) (*paginate.Cursor[ledger.Ledger], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) UpdateLedgerMetadata(ctx context.Context, name string, m map[string]string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) DeleteLedgerMetadata(ctx context.Context, param string, key string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) DeleteBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) RestoreBucket(ctx context.Context, bucket string) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) GetSchemaEnforcementMode(ctx context.Context) ledgercontroller.SchemaEnforcementMode {
	_ = "STUB: not implemented"
	return *new(ledgercontroller.SchemaEnforcementMode)
}

// NewDefaultController creates a DefaultController configured with the provided
// store, listener, replication backend, and optional functional options.
//
// The controller is initialized with a new StateRegistry and a default Numscript
// parser; any of these defaults (and other fields) can be overridden by passing
// Option values. The returned controller is ready for further initialization or use.
func NewDefaultController(
	store Driver,
	listener ledgercontroller.Listener,
	replicationBackend ReplicationBackend,
	opts ...Option,
) *DefaultController {
	_ = "STUB: not implemented"
	return nil
}

type Option func(ctrl *DefaultController)

func WithParser(
	defaultParser ledgercontroller.NumscriptParser,
	machineParser ledgercontroller.NumscriptParser,
	interpreterParser ledgercontroller.NumscriptParser,
) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithDatabaseRetryConfiguration(configuration DatabaseRetryConfiguration) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithMeterProvider(mp metric.MeterProvider) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithTracerProvider(t trace.TracerProvider) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithEnableFeatures(v bool) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithSchemaEnforcementMode(mode ledgercontroller.SchemaEnforcementMode) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

var defaultOptions = []Option{
	WithMeterProvider(noopmetrics.MeterProvider{}),
	WithTracerProvider(nooptracer.TracerProvider{}),
}
