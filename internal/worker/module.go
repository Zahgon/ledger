package worker

import (
	"go.uber.org/fx"
	"google.golang.org/grpc"

	"github.com/formancehq/ledger/internal/replication"
	"github.com/formancehq/ledger/internal/storage"
)

type GRPCServerModuleConfig struct {
	Address       string
	ServerOptions []grpc.ServerOption
}

type ModuleConfig struct {
	AsyncBlockRunnerConfig    storage.AsyncBlockRunnerConfig
	ReplicationConfig         replication.WorkerModuleConfig
	BucketCleanupRunnerConfig storage.BucketCleanupRunnerConfig
}

// NewFXModule constructs an fx.Option that installs the storage async block runner,
// the replication worker, and the bucket cleanup runner modules into an Fx application.
// The provided cfg supplies each submodule's configuration.
func NewFXModule(cfg ModuleConfig) fx.Option {
	_ = "STUB: not implemented"

	// todo: add auto discovery
	return *new(fx.Option)
}

func NewGRPCServerFXModule(cfg GRPCServerModuleConfig) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}

func NewGRPCClientFxModule(
	address string,
	options ...grpc.DialOption,
) fx.Option {
	_ = "STUB: not implemented"
	return *new(fx.Option)
}
