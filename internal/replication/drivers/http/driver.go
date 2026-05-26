package http

import (
	"context"
	"net/http"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/config"
	"github.com/formancehq/ledger/internal/replication/drivers"
)

type Driver struct {
	config     Config
	httpClient *http.Client
}

func (c *Driver) Stop(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (c *Driver) Start(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (c *Driver) Accept(ctx context.Context, logs ...drivers.LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewDriver(config Config, _ logging.Logger) (*Driver, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ drivers.Driver = (*Driver)(nil)

type Config struct {
	URL string `json:"url"`
}

func (c Config) Validate() error { _ = "STUB: not implemented"; return nil }

var _ config.Validator = (*Config)(nil)
