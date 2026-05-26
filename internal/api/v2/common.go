package v2

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/query"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	. "github.com/formancehq/go-libs/v5/pkg/types/collections"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

func getDate(r *http.Request, key string) (*time.Time, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getPIT(r *http.Request) (*time.Time, error) { _ = "STUB: not implemented"; return nil, nil }

func getOOT(r *http.Request) (*time.Time, error) { _ = "STUB: not implemented"; return nil, nil }

func getPipelineID(r *http.Request) string { _ = "STUB: not implemented"; return "" }

func getExporterID(r *http.Request) string { _ = "STUB: not implemented"; return "" }

func getQueryBuilder(r *http.Request) (query.Builder, error) {
	_ = "STUB: not implemented"
	return *new(query.Builder), nil
}

func getExpand(r *http.Request) []string { _ = "STUB: not implemented"; return nil }

func getPaginatedQuery[Options any](
	r *http.Request,
	paginationConfig storagecommon.PaginationConfig,
	column string,
	order paginate.Order,
	modifiers ...func(resourceQuery *storagecommon.ResourceQuery[Options]),
) (storagecommon.PaginatedQuery[Options], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getResourceQuery[v any](r *http.Request, modifiers ...func(*v) error) (*storagecommon.ResourceQuery[v], error) {
	_ = "STUB: not implemented"
	return nil, nil
}
