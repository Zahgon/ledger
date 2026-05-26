package api

import (
	_ "embed"

	"go.uber.org/fx"

	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

type BulkConfig struct {
	MaxSize  int
	Parallel int
}

type Config struct {
	Version    string
	Debug      bool
	Bulk       BulkConfig
	Pagination storagecommon.PaginationConfig
	Exporters  bool
}

func Module(cfg Config) fx.Option { _ = "STUB: not implemented"; return *new(fx.Option) }
