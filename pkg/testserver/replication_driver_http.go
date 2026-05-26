package testserver

import (
	"context"
	"net/http/httptest"
	"sync"

	"github.com/stretchr/testify/require"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type HTTPDriver struct {
	srv       *httptest.Server
	collector *Collector
}

func (h *HTTPDriver) Clear(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (h *HTTPDriver) Config() map[string]any { _ = "STUB: not implemented"; return nil }

func (h *HTTPDriver) Name() string { _ = "STUB: not implemented"; return "" }

func (h *HTTPDriver) ReadMessages(_ context.Context) ([]drivers.LogWithLedger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ Driver = &HTTPDriver{}

func NewHTTPDriver(t interface {
	require.TestingT
	Cleanup(func())
}, collector *Collector) Driver {
	_ = "STUB: not implemented"
	return *new(Driver)
}

type Collector struct {
	mu       sync.Mutex
	messages []drivers.LogWithLedger
}

func NewCollector() *Collector { _ = "STUB: not implemented"; return nil }
