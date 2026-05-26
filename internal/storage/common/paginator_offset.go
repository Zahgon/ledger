package common

import (
	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
)

type OffsetPaginator[ResourceType, OptionsType any] struct {
	query OffsetPaginatedQuery[OptionsType]
}

//nolint:unused
func (o OffsetPaginator[ResourceType, OptionsType]) Paginate(sb *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:unused
func (o OffsetPaginator[ResourceType, OptionsType]) BuildCursor(ret []ResourceType) (*paginate.Cursor[ResourceType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Page with transactions before

// Page with transactions after

// Check for potential overflow

//nolint:unused
func (o OffsetPaginator[ResourceType, OptionsType]) OrderExpression() string {
	_ = "STUB: not implemented"
	return ""
}

var _ Paginator[any] = &OffsetPaginator[any, any]{}

func newOffsetPaginator[ResourceType, OptionsType any](
	query OffsetPaginatedQuery[OptionsType],
) OffsetPaginator[ResourceType, OptionsType] {
	_ = "STUB: not implemented"
	return nil
}
