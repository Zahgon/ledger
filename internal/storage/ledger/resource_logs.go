package ledger

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

type logsResourceHandler struct {
	store *Store
}

func (h logsResourceHandler) Schema() queries.EntitySchema {
	_ = "STUB: not implemented"
	return *new(queries.EntitySchema)
}

func (h logsResourceHandler) BuildDataset(_ common.RepositoryHandlerBuildContext[any]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h logsResourceHandler) ResolveFilter(_ common.ResourceQuery[any], operator, property string, value any) (string, []any, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func (h logsResourceHandler) Expand(_ common.ResourceQuery[any], _ string) (*bun.SelectQuery, *common.JoinCondition, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (h logsResourceHandler) Project(_ common.ResourceQuery[any], selectQuery *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ common.RepositoryHandler[any] = logsResourceHandler{}
