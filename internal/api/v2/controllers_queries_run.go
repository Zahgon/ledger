package v2

import (
	"net/http"

	_ "github.com/pkg/errors"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	"github.com/formancehq/ledger/internal/queries"
	storage "github.com/formancehq/ledger/internal/storage/common"
)

func runQuery(paginationConfig storage.PaginationConfig) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

func getJsonResponse(r *http.Request, w http.ResponseWriter, resource queries.ResourceKind, cursor paginate.Cursor[any]) error {
	_ = "STUB: not implemented"
	return nil
}
