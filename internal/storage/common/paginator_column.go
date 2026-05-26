package common

import (
	"math/big"
	"reflect"

	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	"github.com/formancehq/ledger/internal/queries"
)

type columnPaginator[ResourceType, OptionsType any] struct {
	fieldType queries.FieldType
	fieldName string
	query     ColumnPaginatedQuery[OptionsType]
}

//nolint:unused
func (o columnPaginator[ResourceType, OptionsType]) Paginate(sb *bun.SelectQuery) (*bun.SelectQuery, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Fetch one additional item to find the next token

//nolint:unused
func (o columnPaginator[ResourceType, OptionsType]) BuildCursor(ret []ResourceType) (*paginate.Cursor[ResourceType], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

//nolint:unused
func (o columnPaginator[ResourceType, OptionsType]) OrderExpression() string {
	_ = "STUB: not implemented"
	return ""
}

var _ Paginator[any] = &columnPaginator[any, any]{}

//nolint:unused
func findPaginationFieldPath(v any, paginationColumn string) []reflect.StructField {
	_ = "STUB: not implemented"
	return nil
}

// If the field is a pointer, we unreference it to target the concrete type
// For example:
// type Object struct {
//     *AnotherObject
// }

//nolint:unused
func checkTag(field reflect.StructField, paginationColumn string) []reflect.StructField {
	_ = "STUB: not implemented"
	return nil
}

//nolint:unused
func findPaginationField(v any, fields ...reflect.StructField) *big.Int {
	_ = "STUB: not implemented"
	return nil
}

func newColumnPaginator[ResourceType, OptionsType any](
	query ColumnPaginatedQuery[OptionsType],
	fieldName string,
	fieldType queries.FieldType,
) columnPaginator[ResourceType, OptionsType] {
	_ = "STUB: not implemented"
	return nil
}

func convertPaginationIDToSQLType(fieldType queries.FieldType, id *big.Int) any {
	_ = "STUB: not implemented"
	return *new(any)
}
