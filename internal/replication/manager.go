package replication

import (
	"context"
	"sync"
	"time"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/replication/drivers"
)

type Manager struct {
	mu sync.Mutex

	stopChannel        chan chan error
	storage            Storage
	pipelines          map[string]*PipelineHandler
	pipelinesWaitGroup sync.WaitGroup
	logger             logging.Logger

	driverFactory drivers.Factory
	drivers       map[string]*DriverFacade

	pipelineOptions          []PipelineOption
	exportersConfigValidator ConfigValidator
	syncPeriod               time.Duration
	started                  chan struct{}
}

func (m *Manager) CreateExporter(ctx context.Context, configuration ledger.ExporterConfiguration) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) initExporter(exporterID string) error { _ = "STUB: not implemented"; return nil }

func (m *Manager) stopDriver(ctx context.Context, driver drivers.Driver) {
	_ = "STUB: not implemented"
	return
}

func (m *Manager) StartPipeline(ctx context.Context, pipelineID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) startPipeline(ctx context.Context, pipeline ledger.Pipeline) (*PipelineHandler, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Detach the context as once the process of pipeline initialisation is started, we must not stop it

// ignore the cancel function, as it will be called by the pipeline at its end

func (m *Manager) stopPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) StopPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) stopPipelines(ctx context.Context) { _ = "STUB: not implemented"; return }

func (m *Manager) stopExporterIfNeeded(ctx context.Context, handler *PipelineHandler) {
	_ = "STUB: not implemented"
	// Check if the exporter associated to the pipeline is still in used
	return
}

// Exporter still used, keep it

func (m *Manager) synchronizePipelines(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

// Stop pipelines that are now disabled (or deleted)

func (m *Manager) Started() <-chan struct{} { _ = "STUB: not implemented"; return nil }

func (m *Manager) Run(ctx context.Context) { _ = "STUB: not implemented"; return }

// copy to prevent data race when setting the stopChannel to nil

func (m *Manager) GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) Stop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (m *Manager) GetDriver(name string) *DriverFacade { _ = "STUB: not implemented"; return nil }

func (m *Manager) GetExporter(ctx context.Context, id string) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) stopExporter(ctx context.Context, exporterID string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) DeleteExporter(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) UpdateExporter(ctx context.Context, id string, configuration ledger.ExporterConfiguration) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) CreatePipeline(ctx context.Context, config ledger.PipelineConfiguration) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m *Manager) DeletePipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) ResetPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func NewManager(
	storageDriver Storage,
	driverFactory drivers.Factory,
	logger logging.Logger,
	exportersConfigValidator ConfigValidator,
	options ...Option,
) *Manager {
	_ = "STUB: not implemented"
	return nil
}

type Option func(r *Manager)

func WithPipelineOptions(options ...PipelineOption) Option {
	_ = "STUB: not implemented"
	return *new(Option)
}

func WithSyncPeriod(period time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

var defaultOptions = []Option{
	WithSyncPeriod(time.Minute),
}
