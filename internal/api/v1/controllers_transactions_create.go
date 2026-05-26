package v1

import (
	"encoding/json"
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

type Script struct {
	ledgercontroller.Script
	Vars map[string]json.RawMessage `json:"vars"`
}

func (s Script) ToCore() (*ledgercontroller.Script, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Is a monetary

type CreateTransactionRequest struct {
	Postings  ledger.Postings   `json:"postings"`
	Script    Script            `json:"script"`
	Timestamp time.Time         `json:"timestamp"`
	Reference string            `json:"reference"`
	Metadata  metadata.Metadata `json:"metadata" swaggertype:"object"`
}

func createTransaction(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }
