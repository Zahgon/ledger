package ledger

import (
	"github.com/invopop/jsonschema"
	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"
)

type Transactions struct {
	Transactions []TransactionData `json:"transactions"`
}

type TransactionData struct {
	Postings  Postings          `json:"postings" bun:"postings,type:jsonb"`
	Metadata  metadata.Metadata `json:"metadata" bun:"metadata,type:jsonb,default:'{}'"`
	Timestamp time.Time         `json:"timestamp" bun:"timestamp,type:timestamp without time zone,nullzero"`
	Reference string            `json:"reference,omitempty" bun:"reference,type:varchar,unique,nullzero"`
}

func (data TransactionData) WithPostings(postings ...Posting) TransactionData {
	_ = "STUB: not implemented"
	return *new(TransactionData)
}

func NewTransactionData() TransactionData { _ = "STUB: not implemented"; return *new(TransactionData) }

type Transaction struct {
	bun.BaseModel `bun:"table:transactions,alias:transactions"`

	TransactionData
	ID         *uint64    `json:"id" bun:"id,type:numeric"`
	InsertedAt time.Time  `json:"insertedAt,omitempty" bun:"inserted_at,type:timestamp without time zone,nullzero"`
	UpdatedAt  time.Time  `json:"updatedAt,omitempty" bun:"updated_at,type:timestamp without time zone,nullzero"`
	RevertedAt *time.Time `json:"revertedAt,omitempty" bun:"reverted_at,type:timestamp without time zone"`
	// PostCommitVolumes are the volumes of each account/asset after a transaction has been committed.
	// Those volumes will never change as those are computed in flight.
	PostCommitVolumes PostCommitVolumes `json:"postCommitVolumes,omitempty" bun:"post_commit_volumes,type:jsonb"`
	// PostCommitEffectiveVolumes are the volumes of each account/asset after the transaction TransactionData.Timestamp.
	// Those volumes are also computed in flight, but can be updated if a transaction is inserted in the past.
	PostCommitEffectiveVolumes PostCommitVolumes `json:"postCommitEffectiveVolumes,omitempty" bun:"post_commit_effective_volumes,type:jsonb,scanonly"`
	Template                   string            `json:"template,omitempty" bun:"template,type:text"`
}

func (Transaction) JSONSchemaExtend(schema *jsonschema.Schema) { _ = "STUB: not implemented"; return }

func (tx Transaction) Reverse() Transaction { _ = "STUB: not implemented"; return *new(Transaction) }

func (tx Transaction) WithID(id uint64) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithPostings(postings ...Posting) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithReference(ref string) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithTimestamp(ts time.Time) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithMetadata(m metadata.Metadata) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithInsertedAt(date time.Time) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithTemplate(template string) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) InvolvedDestinations() map[string][]string {
	_ = "STUB: not implemented"
	return nil
}

func (tx Transaction) InvolvedAccounts() []string { _ = "STUB: not implemented"; return nil }

func (tx Transaction) VolumeUpdates() []AccountsVolumes { _ = "STUB: not implemented"; return nil }

func (tx Transaction) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (tx Transaction) IsReverted() bool { _ = "STUB: not implemented"; return false }

func (tx Transaction) WithRevertedAt(timestamp time.Time) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithPostCommitVolumes(volumes PostCommitVolumes) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithPostCommitEffectiveVolumes(volumes PostCommitVolumes) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func (tx Transaction) WithUpdatedAt(at time.Time) Transaction {
	_ = "STUB: not implemented"
	return *new(Transaction)
}

func NewTransaction() Transaction { _ = "STUB: not implemented"; return *new(Transaction) }

func (tx *Transaction) AccountsWithDefaultMetadata(schema *Schema, accountMetadata map[string]metadata.Metadata) []AccountWithDefaultMetadata {
	_ = "STUB: not implemented"
	return nil
}
