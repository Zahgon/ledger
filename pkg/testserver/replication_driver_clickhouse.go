package testserver

import (
	"context"
	"sync"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type ClickhouseDriver struct {
	client driver.Conn
	dsn    string
	mu     sync.Mutex
	logger logging.Logger
}

func (h *ClickhouseDriver) initClient() error { _ = "STUB: not implemented"; return nil }

func (h *ClickhouseDriver) Clear(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (h *ClickhouseDriver) ReadMessages(ctx context.Context) ([]drivers.LogWithLedger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *ClickhouseDriver) Config() map[string]any { _ = "STUB: not implemented"; return nil }

func (h *ClickhouseDriver) Name() string { _ = "STUB: not implemented"; return "" }

var _ Driver = &ClickhouseDriver{}

func NewClickhouseDriver(logger logging.Logger, dsn string) Driver {
	_ = "STUB: not implemented"
	return *new(Driver)
}
