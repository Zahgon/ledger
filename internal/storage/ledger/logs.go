package ledger

import (
	"context"
	"database/sql/driver"
	"encoding/json"

	ledger "github.com/formancehq/ledger/internal"
)

// Log override ledger.Log to be able to properly read/write payload which is jsonb
// on the database and 'any' on the Log structure (data column)
type Log struct {
	*ledger.Log `bun:",extend"`

	Ledger  string     `bun:"ledger,type:varchar"`
	Data    RawMessage `bun:"data,type:jsonb"`
	Memento []byte     `bun:"memento,type:bytea"`
}

func (log Log) ToCore() ledger.Log { _ = "STUB: not implemented"; return *new(ledger.Log) }

type RawMessage json.RawMessage

func (j RawMessage) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

func (store *Store) InsertLog(ctx context.Context, log *ledger.Log) error {
	_ = "STUB: not implemented"
	return nil
}

// We lock logs table as we need than the last log does not change until the transaction commit

func (store *Store) ReadLogWithIdempotencyKey(ctx context.Context, key string) (*ledger.Log, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
