package ledger

type RuntimeType string

const (
	RuntimeMachine                 RuntimeType = "machine"
	RuntimeExperimentalInterpreter RuntimeType = "experimental-interpreter"
)

type TransactionTemplate struct {
	Description string      `json:"description"`
	Script      string      `json:"script"`
	Runtime     RuntimeType `json:"runtime,omitempty"`
}

type TransactionTemplates map[string]TransactionTemplate

func (t TransactionTemplates) Validate() error { _ = "STUB: not implemented"; return nil }
