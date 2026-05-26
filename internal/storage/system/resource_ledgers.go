package system

import (
	"regexp"

	"github.com/uptrace/bun"

	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

var (
	featuresRegex = regexp.MustCompile(`features\[(.+)]`)
)

type ledgersResourceHandler struct {
	store *DefaultStore
}

func (h ledgersResourceHandler) Schema() queries.EntitySchema {
	_ = "STUB: not implemented"
	return *new(queries.EntitySchema)
}

func (h ledgersResourceHandler) BuildDataset(ctx common.RepositoryHandlerBuildContext[ListLedgersQueryPayload]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Only filter out deleted ledgers if IncludeDeleted is false (default behavior)

func (h ledgersResourceHandler) ResolveFilter(_ common.ResourceQuery[ListLedgersQueryPayload], operator, property string, value any) (string, []any, error) {
	_ = "STUB: not implemented"
	return "", nil, nil
}

func (h ledgersResourceHandler) Project(_ common.ResourceQuery[ListLedgersQueryPayload], selectQuery *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (h ledgersResourceHandler) Expand(_ common.ResourceQuery[ListLedgersQueryPayload], _ string) (*bun.SelectQuery, *common.JoinCondition, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

var _ common.RepositoryHandler[ListLedgersQueryPayload] = ledgersResourceHandler{}
