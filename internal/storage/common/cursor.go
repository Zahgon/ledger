package common

import (
	"context"
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
)

// todo: backport in go libs
func Extract[OF any](
	r *http.Request,
	defaulter func() (*InitialPaginatedQuery[OF], error),
	modifiers ...func(query *InitialPaginatedQuery[OF]) error,
) (PaginatedQuery[OF], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func UnmarshalCursor[Options any](v string, modifiers ...func(query *InitialPaginatedQuery[Options]) error) (PaginatedQuery[Options], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// todo: we should better rely on schema to determine the type of cursor

// Offset defined, this is an offset cursor

// Offset defined, this is an offset cursor

func Iterate[OF any, Options any](
	ctx context.Context,
	initialQuery InitialPaginatedQuery[Options],
	iterator func(ctx context.Context, q PaginatedQuery[Options]) (*paginate.Cursor[OF], error),
	cb func(cursor *paginate.Cursor[OF]) error,
) error {
	_ = "STUB: not implemented"
	return nil
}

func encodeCursor[OptionsType any, PaginatedQueryType PaginatedQuery[OptionsType]](v *PaginatedQueryType) string {
	_ = "STUB: not implemented"
	return ""
}
