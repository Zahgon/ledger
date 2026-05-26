package system

import (
	"time"

	"go.uber.org/fx"

	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

type DatabaseRetryConfiguration struct {
	MaxRetry int
	Delay    time.Duration
}

type ModuleConfiguration struct {
	NSCacheConfiguration       ledgercontroller.CacheConfiguration
	DatabaseRetryConfiguration DatabaseRetryConfiguration
	EnableFeatures             bool
	NumscriptInterpreter       bool
	// Ignored whenever NumscriptInterpreter is set to false
	NumscriptInterpreterFlags []string
	SchemaEnforcementMode     ledgercontroller.SchemaEnforcementMode
}

func NewFXModule(configuration ModuleConfiguration) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}
