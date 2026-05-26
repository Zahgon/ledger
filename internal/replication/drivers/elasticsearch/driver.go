package elasticsearch

import (
	"context"

	"github.com/olivere/elastic/v7"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type Driver struct {
	config Config
	client *elastic.Client
	logger logging.Logger
}

func (driver *Driver) Stop(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (driver *Driver) Start(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (driver *Driver) Client() *elastic.Client { _ = "STUB: not implemented"; return nil }

func (driver *Driver) Accept(ctx context.Context, logs ...drivers.LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewDriver(config Config, logger logging.Logger) (*Driver, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ drivers.Driver = (*Driver)(nil)

type DocID struct {
	LogID  uint64 `json:"logID"`
	Ledger string `json:"ledger,omitempty"`
}

func (docID DocID) String() string { _ = "STUB: not implemented"; return "" }
