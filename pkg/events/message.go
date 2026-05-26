package events

import (
	"github.com/formancehq/go-libs/v5/pkg/messaging/publish"
	"github.com/formancehq/go-libs/v5/pkg/types/metadata"

	ledger "github.com/formancehq/ledger/internal"
)

type CommittedTransactions struct {
	Ledger          string                       `json:"ledger"`
	Transactions    []ledger.Transaction         `json:"transactions"`
	AccountMetadata map[string]metadata.Metadata `json:"accountMetadata"`
}

func NewEventCommittedTransactions(txs CommittedTransactions) publish.EventMessage {
	_ = "STUB: not implemented"
	return *new(publish.EventMessage)
}

type SavedMetadata struct {
	Ledger     string            `json:"ledger"`
	TargetType string            `json:"targetType"`
	TargetID   string            `json:"targetId"`
	Metadata   metadata.Metadata `json:"metadata"`
}

func NewEventSavedMetadata(savedMetadata SavedMetadata) publish.EventMessage {
	_ = "STUB: not implemented"
	return *new(publish.EventMessage)
}

type RevertedTransaction struct {
	Ledger              string             `json:"ledger"`
	RevertedTransaction ledger.Transaction `json:"revertedTransaction"`
	RevertTransaction   ledger.Transaction `json:"revertTransaction"`
}

func NewEventRevertedTransaction(revertedTransaction RevertedTransaction) publish.EventMessage {
	_ = "STUB: not implemented"
	return *new(publish.EventMessage)
}

type DeletedMetadata struct {
	Ledger     string `json:"ledger"`
	TargetType string `json:"targetType"`
	TargetID   any    `json:"targetId"`
	Key        string `json:"key"`
}

func NewEventDeletedMetadata(deletedMetadata DeletedMetadata) publish.EventMessage {
	_ = "STUB: not implemented"
	return *new(publish.EventMessage)
}

type InsertedSchema struct {
	Ledger string        `json:"ledger"`
	Schema ledger.Schema `json:"schema"`
}

func NewEventInsertedSchema(insertedSchema InsertedSchema) publish.EventMessage {
	_ = "STUB: not implemented"
	return *new(publish.EventMessage)
}
