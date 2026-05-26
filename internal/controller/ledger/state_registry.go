package ledger

import (
	"sync"

	ledger "github.com/formancehq/ledger/internal"
)

type State struct {
	bucket   string
	upToDate bool
}

type StateRegistry struct {
	mu      sync.Mutex
	ledgers map[string]*State
}

func (r *StateRegistry) Upsert(l ledger.Ledger) bool { _ = "STUB: not implemented"; return false }

func (r *StateRegistry) SetUpToDate(name string) { _ = "STUB: not implemented"; return }

func (r *StateRegistry) IsUpToDate(name string) bool { _ = "STUB: not implemented"; return false }

func NewStateRegistry() *StateRegistry { _ = "STUB: not implemented"; return nil }
