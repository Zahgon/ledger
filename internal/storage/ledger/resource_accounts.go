package ledger

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

type accountsResourceHandler struct {
	store *Store
}

func (h accountsResourceHandler) Schema() queries.EntitySchema {
	_ = "STUB: not implemented"
	return *new(queries.EntitySchema)
}

func (h accountsResourceHandler) BuildDataset(opts common.RepositoryHandlerBuildContext[any]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h accountsResourceHandler) ResolveFilter(opts common.ResourceQuery[any], operator, property string, value any) (string, []any, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func (h accountsResourceHandler) Project(_ common.ResourceQuery[any], selectQuery *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h accountsResourceHandler) Expand(opts common.ResourceQuery[any], property string) (*bun.SelectQuery, *common.JoinCondition, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

var _ common.RepositoryHandler[any] = accountsResourceHandler{}
