package v1

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	ledgercontroller "github.com/formancehq/ledger/internal/controller/ledger"
	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

func getCommandParameters[INPUT any](r *http.Request, input INPUT) ledgercontroller.Parameters[INPUT] {
	_ = "STUB: not implemented"
	return nil
}

func getPaginatedQuery[Options any](
	r *http.Request,
	defaultColumn string,
	defaultOrder paginate.Order,
	modifiers ...func(resourceQuery *storagecommon.ResourceQuery[Options]) error,
) (storagecommon.PaginatedQuery[Options], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getResourceQuery[v any](r *http.Request, modifiers ...func(*v) error) (*storagecommon.ResourceQuery[v], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getPIT(r *http.Request) (*time.Time, error) { _ = "STUB: not implemented"; return nil, nil }

func getOOT(r *http.Request) (*time.Time, error) { _ = "STUB: not implemented"; return nil, nil }

func getDate(r *http.Request, key string) (*time.Time, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
