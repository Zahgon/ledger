package bulking

import (
	"encoding/json"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	ledger "github.com/formancehq/ledger/internal"
	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
)

const (
	ActionCreateTransaction = "CREATE_TRANSACTION"
	ActionAddMetadata       = "ADD_METADATA"
	ActionRevertTransaction = "REVERT_TRANSACTION"
	ActionDeleteMetadata    = "DELETE_METADATA"
)

type Bulk chan BulkElement

type BulkElement struct {
	Action         string `json:"action"`
	IdempotencyKey string `json:"ik"`
	Data           any    `json:"data"`
}

func (b BulkElement) GetAction() string { _ = "STUB: not implemented"; return "" }

func (b *BulkElement) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func UnmarshalBulkElementPayload(action string, data []byte) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

type BulkElementResult struct {
	Error     error
	Data      any    `json:"data,omitempty"`
	LogID     uint64 `json:"logID"`
	ElementID int    `json:"elementID"`
}

type AddMetadataRequest struct {
	TargetType string            `json:"targetType"`
	TargetID   json.RawMessage   `json:"targetId"`
	Metadata   metadata.Metadata `json:"metadata"`
}

type RevertTransactionRequest struct {
	ID              uint64            `json:"id"`
	Force           bool              `json:"force"`
	AtEffectiveDate bool              `json:"atEffectiveDate"`
	Metadata        metadata.Metadata `json:"metadata"`
}

type DeleteMetadataRequest struct {
	TargetType string          `json:"targetType"`
	TargetID   json.RawMessage `json:"targetId"`
	Key        string          `json:"key"`
}

type TransactionRequest struct {
	Postings        ledger.Postings              `json:"postings"`
	Script          ledgercontroller.ScriptV1    `json:"script"`
	Timestamp       time.Time                    `json:"timestamp"`
	Reference       string                       `json:"reference"`
	Metadata        metadata.Metadata            `json:"metadata" swaggertype:"object"`
	AccountMetadata map[string]metadata.Metadata `json:"accountMetadata"`
	Runtime         ledger.RuntimeType           `json:"runtime,omitempty"`
	Force           bool                         `json:"force"`
}

func (req TransactionRequest) ToCore() (*ledgercontroller.CreateTransaction, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
