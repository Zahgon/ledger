package testserver

import (
	"context"
	"sync"

	"github.com/olivere/elastic/v7"

	"github.com/formancehq/ledger/internal/replication/drivers"
)

type ElasticDriver struct {
	mu       sync.Mutex
	endpoint string
	client   *elastic.Client
}

func (h *ElasticDriver) Clear(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (h *ElasticDriver) ReadMessages(ctx context.Context) ([]drivers.LogWithLedger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h *ElasticDriver) Config() map[string]any { _ = "STUB: not implemented"; return nil }

func (h *ElasticDriver) Name() string { _ = "STUB: not implemented"; return "" }

var _ Driver = &ElasticDriver{}

func NewElasticDriver(endpoint string) Driver { _ = "STUB: not implemented"; return *new(Driver) }
