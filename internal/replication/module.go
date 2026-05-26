package replication

import (
	"time"

	"go.uber.org/fx"
)

type WorkerModuleConfig struct {
	PushRetryPeriod time.Duration
	PullInterval    time.Duration
	SyncPeriod      time.Duration
	LogsPageSize    uint64
}

// NewWorkerFXModule create a new fx module
func NewWorkerFXModule(cfg WorkerModuleConfig) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}

// decorate the original Factory (implemented by *Registry)
// to abstract the fact we want to batch logs

func NewFXGRPCClientModule() fx.Option { _ = "STUB: not implemented"; return *new(fx.Option) }

func NewFXEmbeddedClientModule() fx.Option { _ = "STUB: not implemented"; return *new(fx.Option) }
