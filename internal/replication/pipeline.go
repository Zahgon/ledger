package replication

import (
	"context"
	"time"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/replication/drivers"
)

var (
	DefaultPullInterval    = 10 * time.Second
	DefaultPushRetryPeriod = 10 * time.Second
)

type PipelineHandlerConfig struct {
	PullInterval    time.Duration
	PushRetryPeriod time.Duration
	LogsPageSize    uint64
}

type PipelineOption func(config *PipelineHandlerConfig)

func WithPullPeriod(v time.Duration) PipelineOption {
	_ = "STUB: not implemented"
	return *new(PipelineOption)
}

func WithPushRetryPeriod(v time.Duration) PipelineOption {
	_ = "STUB: not implemented"
	return *new(PipelineOption)
}

func WithLogsPageSize(v uint64) PipelineOption {
	_ = "STUB: not implemented"
	return *new(PipelineOption)
}

var (
	defaultPipelineOptions = []PipelineOption{
		WithPullPeriod(DefaultPullInterval),
		WithPushRetryPeriod(DefaultPushRetryPeriod),
		WithLogsPageSize(100),
	}
)

type PipelineHandler struct {
	pipeline       ledger.Pipeline
	stopChannel    chan chan error
	store          LogFetcher
	exporter       drivers.Driver
	pipelineConfig PipelineHandlerConfig
	logger         logging.Logger
}

func (p *PipelineHandler) Run(ctx context.Context, ingestedLogs chan uint64) {
	_ = "STUB: not implemented"
	return
}

func (p *PipelineHandler) Shutdown(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func NewPipelineHandler(
	pipeline ledger.Pipeline,
	store LogFetcher,
	driver drivers.Driver,
	logger logging.Logger,
	opts ...PipelineOption,
) *PipelineHandler {
	_ = "STUB: not implemented"
	return nil
}
