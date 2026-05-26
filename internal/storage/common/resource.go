package common

import (
	"context"

	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/query"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	"github.com/formancehq/ledger/internal/queries"
)

func ConvertOperatorToSQL(operator string) string { _ = "STUB: not implemented"; return "" }

type JoinCondition struct {
	Left  string
	Right string
}

type PropertyValidator interface {
	Validate(string, string, any) error
}
type PropertyValidatorFunc func(string, string, any) error

func (p PropertyValidatorFunc) Validate(operator string, key string, value any) error {
	_ = "STUB: not implemented"
	return nil
}

func AcceptOperators(operators ...string) PropertyValidator {
	_ = "STUB: not implemented"
	return *new(PropertyValidator)
}

type RepositoryHandlerBuildContext[Opts any] struct {
	ResourceQuery[Opts]
	filters map[string][]any
}

func (ctx RepositoryHandlerBuildContext[Opts]) UseFilter(v string, matchers ...func(value any) bool) bool {
	_ = "STUB: not implemented"
	return false
}

// Return true if at least one value matches all matchers

type RepositoryHandler[Opts any] interface {
	Schema() queries.EntitySchema
	BuildDataset(query RepositoryHandlerBuildContext[Opts]) (*bun.SelectQuery, error)
	ResolveFilter(query ResourceQuery[Opts], operator, property string, value any) (string, []any, error)
	Project(query ResourceQuery[Opts], selectQuery *bun.SelectQuery) (*bun.SelectQuery, error)
	Expand(query ResourceQuery[Opts], property string) (*bun.SelectQuery, *JoinCondition, error)
}

type ResourceRepository[ResourceType, OptionsType any] struct {
	resourceHandler RepositoryHandler[OptionsType]
}

func (r *ResourceRepository[ResourceType, OptionsType]) validateFilters(builder query.Builder) (map[string][]any, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *ResourceRepository[ResourceType, OptionsType]) buildFilteredDataset(q ResourceQuery[OptionsType]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Convert filters to where clause

func (r *ResourceRepository[ResourceType, OptionsType]) expand(dataset *bun.SelectQuery, q ResourceQuery[OptionsType]) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *ResourceRepository[ResourceType, OptionsType]) GetOne(ctx context.Context, query ResourceQuery[OptionsType]) (*ResourceType, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *ResourceRepository[ResourceType, OptionsType]) Count(ctx context.Context, query ResourceQuery[OptionsType]) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func NewResourceRepository[ResourceType, OptionsType any](
	handler RepositoryHandler[OptionsType],
) *ResourceRepository[ResourceType, OptionsType] {
	_ = "STUB: not implemented"
	return nil
}

type PaginatedResourceRepository[ResourceType, OptionsType any] struct {
	defaultPaginationColumn string
	defaultOrder            paginate.Order
	*ResourceRepository[ResourceType, OptionsType]
}

func (r *PaginatedResourceRepository[ResourceType, OptionsType]) Paginate(
	ctx context.Context,
	paginationQuery PaginatedQuery[OptionsType],
) (*paginate.Cursor[ResourceType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Qualify the sort column with "dataset." so that LEFT JOINed expand CTEs
// cannot introduce an ambiguous column name (e.g. a future expand that also
// selects "id"). No expand today conflicts, but this makes it safe by construction.

func NewPaginatedResourceRepository[ResourceType, OptionsType any](
	handler RepositoryHandler[OptionsType],
	defaultPaginationColumn string,
	defaultOrder paginate.Order,
) *PaginatedResourceRepository[ResourceType, OptionsType] {
	_ = "STUB: not implemented"
	return nil
}

type PaginatedResourceRepositoryMapper[ToResourceType any, OriginalResourceType interface {
	ToCore() ToResourceType
}, OptionsType any] struct {
	*PaginatedResourceRepository[OriginalResourceType, OptionsType]
}

func (m PaginatedResourceRepositoryMapper[ToResourceType, OriginalResourceType, OptionsType]) Paginate(
	ctx context.Context,
	paginatedQuery PaginatedQuery[OptionsType],
) (*paginate.Cursor[ToResourceType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (m PaginatedResourceRepositoryMapper[ToResourceType, OriginalResourceType, OptionsType]) GetOne(
	ctx context.Context,
	query ResourceQuery[OptionsType],
) (*ToResourceType, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewPaginatedResourceRepositoryMapper[ToResourceType any, OriginalResourceType interface {
	ToCore() ToResourceType
}, OptionsType any](
	handler RepositoryHandler[OptionsType],
	defaultPaginationColumn string,
	defaultOrder paginate.Order,
) *PaginatedResourceRepositoryMapper[ToResourceType, OriginalResourceType, OptionsType] {
	_ = "STUB: not implemented"
	return nil
}

type ResourceQuery[Opts any] struct {
	PIT     *time.Time    `json:"pit"`
	OOT     *time.Time    `json:"oot"`
	Builder query.Builder `json:"qb"`
	Expand  []string      `json:"expand,omitempty"`
	Opts    Opts          `json:"opts"`
}

func (rq ResourceQuery[Opts]) UsePIT() bool { _ = "STUB: not implemented"; return false }

func (rq ResourceQuery[Opts]) UseOOT() bool { _ = "STUB: not implemented"; return false }

func (rq *ResourceQuery[Opts]) UnmarshalJSON(data []byte) error {
	_ = "STUB: not implemented"
	return nil
}

type Resource[ResourceType, OptionsType any] interface {
	GetOne(ctx context.Context, query ResourceQuery[OptionsType]) (*ResourceType, error)
	Count(ctx context.Context, query ResourceQuery[OptionsType]) (int, error)
}

type PaginatedResource[ResourceType, OptionsType any] interface {
	Resource[ResourceType, OptionsType]
	Paginate(ctx context.Context, paginationOptions PaginatedQuery[OptionsType]) (*paginate.Cursor[ResourceType], error)
}
