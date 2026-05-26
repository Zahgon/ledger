package ledger

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

type transactionsResourceHandler struct {
	store *Store
}

func (h transactionsResourceHandler) Schema() queries.EntitySchema {
	_ = "STUB: not implemented"
	return *new(queries.EntitySchema)
}

func (h transactionsResourceHandler) BuildDataset(opts common.RepositoryHandlerBuildContext[any]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Always use ColumnExpr to create reverted_at alias to avoid ambiguity

func (h transactionsResourceHandler) ResolveFilter(_ common.ResourceQuery[any], operator, property string, value any) (string, []any, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

// Duplicate args for sources and destinations

func (h transactionsResourceHandler) Project(_ common.ResourceQuery[any], selectQuery *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h transactionsResourceHandler) Expand(_ common.ResourceQuery[any], property string) (*bun.SelectQuery, *common.JoinCondition, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

var _ common.RepositoryHandler[any] = transactionsResourceHandler{}
