package ledger

import (
	"sync"
	"sync/atomic"

	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/bucket"
)

type Factory interface {
	Create(bucket.Bucket, ledger.Ledger) *Store
}

type DefaultFactory struct {
	db      *bun.DB
	options []Option

	mu          sync.Mutex
	bucketFlags map[string]*atomic.Bool
}

func NewFactory(db *bun.DB, options ...Option) *DefaultFactory {
	_ = "STUB: not implemented"
	return nil
}

func (d *DefaultFactory) Create(b bucket.Bucket, l ledger.Ledger) *Store {
	_ = "STUB: not implemented"
	return nil
}
