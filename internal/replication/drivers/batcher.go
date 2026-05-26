package drivers

import (
	"context"
	"sync"
	"time"

	"go.vallahaye.net/batcher"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
)

type Batcher struct {
	Driver
	mu       sync.Mutex
	batcher  *batcher.Batcher[LogWithLedger, error]
	cancel   context.CancelFunc
	stopped  chan struct{}
	batching Batching
	logger   logging.Logger
}

func (b *Batcher) Accept(ctx context.Context, logs ...LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *Batcher) commit(ctx context.Context, logs batcher.Operations[LogWithLedger, error]) {
	_ = "STUB: not implemented"
	return
}

func (b *Batcher) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func (b *Batcher) Stop(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

func newBatcher(driver Driver, batching Batching, logger logging.Logger) *Batcher {
	_ = "STUB: not implemented"
	return nil
}

type Batching struct {
	MaxItems      int           `json:"maxItems"`
	FlushInterval time.Duration `json:"flushInterval"`
}

func (b Batching) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (b *Batching) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (b *Batching) Validate() error { _ = "STUB: not implemented"; return nil }

func (b *Batching) SetDefaults() { _ = "STUB: not implemented"; return }
