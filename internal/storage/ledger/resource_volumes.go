package ledger

import (
	"github.com/uptrace/bun"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

type volumesResourceHandler struct {
	store *Store
}

func (h volumesResourceHandler) Schema() queries.EntitySchema {
	_ = "STUB: not implemented"
	return *new(queries.EntitySchema)
}

func (h volumesResourceHandler) BuildDataset(query common.RepositoryHandlerBuildContext[ledger.GetVolumesOptions]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h volumesResourceHandler) ResolveFilter(
	_ common.ResourceQuery[ledger.GetVolumesOptions],
	operator, property string,
	value any,
) (string, []any, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func (h volumesResourceHandler) Project(
	query common.ResourceQuery[ledger.GetVolumesOptions],
	selectQuery *bun.SelectQuery,
) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h volumesResourceHandler) Expand(_ common.ResourceQuery[ledger.GetVolumesOptions], property string) (*bun.SelectQuery, *common.JoinCondition, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

var _ common.RepositoryHandler[ledger.GetVolumesOptions] = volumesResourceHandler{}
