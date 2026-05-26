package ledger

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/types/time"
)

type SchemaData struct {
	Chart        ChartOfAccounts      `json:"chart" bun:"chart"`
	Transactions TransactionTemplates `json:"transactions,omitempty" bun:"transactions"`
	Queries      QueryTemplates       `json:"queries,omitempty" bun:"queries"`
}

type Schema struct {
	bun.BaseModel `bun:"table:schemas,alias:schemas"`
	SchemaData

	Version   string    `json:"version" bun:"version"`
	CreatedAt time.Time `json:"createdAt" bun:"created_at,nullzero"`
}

func NewSchema(version string, data SchemaData) (Schema, error) {
	_ = "STUB: not implemented"
	return *new(Schema), nil
}
