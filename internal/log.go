package ledger

import (
	"database/sql/driver"

	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"
)

const (
	SetMetadataLogType         LogType = iota // "SET_METADATA"
	NewTransactionLogType                     // "NEW_TRANSACTION"
	RevertedTransactionLogType                // "REVERTED_TRANSACTION"
	DeleteMetadataLogType                     // "DELETE_METADATA"
	InsertedSchemaLogType                     // "INSERTED_SCHEMA"
)

type LogType int16

func (lt LogType) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

func (lt *LogType) Scan(src interface{}) error { _ = "STUB: not implemented"; return nil }

func (lt LogType) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (lt *LogType) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (lt LogType) String() string { _ = "STUB: not implemented"; return "" }

func LogTypeFromString(logType string) LogType { _ = "STUB: not implemented"; return *new(LogType) }

// Log represents atomic actions made on the ledger.
type Log struct {
	bun.BaseModel `bun:"table:logs,alias:logs"`

	Type           LogType    `json:"type" bun:"type,type:log_type"`
	Data           LogPayload `json:"data" bun:"data,type:jsonb"`
	Date           time.Time  `json:"date" bun:"date,type:timestamptz,nullzero"`
	IdempotencyKey string     `json:"idempotencyKey" bun:"idempotency_key,type:varchar(256),unique,nullzero"`
	// IdempotencyHash is a signature used when using IdempotencyKey.
	// It allows checking if the usage of IdempotencyKey matches inputs given on the first idempotency key usage.
	IdempotencyHash string  `json:"idempotencyHash" bun:"idempotency_hash,unique,nullzero"`
	ID              *uint64 `json:"id" bun:"id,unique,type:numeric"`
	Hash            []byte  `json:"hash" bun:"hash,type:bytea"`
	SchemaVersion   string  `json:"schemaVersion,omitempty" bun:"schema_version,nullzero"`
}

func (l Log) WithDate(date time.Time) Log { _ = "STUB: not implemented"; return *new(Log) }

func (l Log) WithIdempotencyKey(key string) Log { _ = "STUB: not implemented"; return *new(Log) }

func (l Log) ChainLog(previous *Log) Log { _ = "STUB: not implemented"; return *new(Log) }

func (l *Log) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

func (l *Log) ComputeHash(previous *Log) { _ = "STUB: not implemented"; return }

// notes(gfyrag): Keep keys ordered! the order matter when hashing the log.

// keep ",omitempty" for the hash!

func (l Log) WithID(i uint64) Log { _ = "STUB: not implemented"; return *new(Log) }

func (l Log) ValidateWithSchema(schema Schema) error { _ = "STUB: not implemented"; return nil }

func NewLog(payload LogPayload) Log { _ = "STUB: not implemented"; return *new(Log) }

type LogPayload interface {
	Type() LogType
	NeedsSchema() bool
	ValidateWithSchema(schema Schema) error
}

type Memento interface {
	GetMemento() any
}

type AccountMetadata map[string]metadata.Metadata

type CreatedTransaction struct {
	Transaction     Transaction     `json:"transaction"`
	AccountMetadata AccountMetadata `json:"accountMetadata"`
}

func (p CreatedTransaction) NeedsSchema() bool { _ = "STUB: not implemented"; return false }

func (p CreatedTransaction) ValidateWithSchema(schema Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (p CreatedTransaction) Type() LogType { _ = "STUB: not implemented"; return *new(LogType) }

var _ LogPayload = (*CreatedTransaction)(nil)

func (p CreatedTransaction) GetMemento() any {
	_ = "STUB: not implemented"
	// Exclude postCommitVolumes and postCommitEffectiveVolumes fields from transactions.
	// We don't want those fields to be part of the hash as they are not part of the decision-making process.
	return *new(any)
}

var _ Memento = (*CreatedTransaction)(nil)

type SavedMetadata struct {
	TargetType string            `json:"targetType"`
	TargetID   any               `json:"targetId"`
	Metadata   metadata.Metadata `json:"metadata"`
}

func (p SavedMetadata) NeedsSchema() bool { _ = "STUB: not implemented"; return false }

func (s SavedMetadata) ValidateWithSchema(schema Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (s SavedMetadata) Type() LogType { _ = "STUB: not implemented"; return *new(LogType) }

var _ LogPayload = (*SavedMetadata)(nil)

func (s *SavedMetadata) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

type DeletedMetadata struct {
	TargetType string `json:"targetType"`
	TargetID   any    `json:"targetId"`
	Key        string `json:"key"`
}

func (p DeletedMetadata) NeedsSchema() bool { _ = "STUB: not implemented"; return false }

func (s DeletedMetadata) ValidateWithSchema(schema Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (s DeletedMetadata) Type() LogType { _ = "STUB: not implemented"; return *new(LogType) }

var _ LogPayload = (*DeletedMetadata)(nil)

func (s *DeletedMetadata) UnmarshalJSON(data []byte) error { _ = "STUB: not implemented"; return nil }

type RevertedTransaction struct {
	RevertedTransaction Transaction `json:"revertedTransaction"`
	RevertTransaction   Transaction `json:"transaction"`
}

func (p RevertedTransaction) NeedsSchema() bool { _ = "STUB: not implemented"; return false }

func (r RevertedTransaction) ValidateWithSchema(schema Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (r RevertedTransaction) Type() LogType { _ = "STUB: not implemented"; return *new(LogType) }

var _ LogPayload = (*RevertedTransaction)(nil)

func (r RevertedTransaction) GetMemento() any { _ = "STUB: not implemented"; return *new(any) }

var _ Memento = (*RevertedTransaction)(nil)

type InsertedSchema struct {
	Schema Schema `json:"schema"`
}

func (p InsertedSchema) NeedsSchema() bool { _ = "STUB: not implemented"; return false }

func (u InsertedSchema) ValidateWithSchema(schema Schema) error {
	_ = "STUB: not implemented"
	return nil
}

func (u InsertedSchema) Type() LogType { _ = "STUB: not implemented"; return *new(LogType) }

var _ LogPayload = (*InsertedSchema)(nil)

func HydrateLog(_type LogType, data []byte) (LogPayload, error) {
	_ = "STUB: not implemented"
	return *new(LogPayload), nil
}

func ComputeIdempotencyHash(inputs any) string { _ = "STUB: not implemented"; return "" }
