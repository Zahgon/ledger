package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/controller/system"
	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

// listLedgers constructs an HTTP handler that lists ledgers with pagination.
// The handler applies the provided pagination configuration (sorted by "id" ascending),
// reads the "includeDeleted" query parameter to include deleted ledgers when set,
// invokes the controller's ListLedgers, and renders the resulting paginated cursor.
func listLedgers(b system.Controller, paginationConfig storagecommon.PaginationConfig) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

// Extract includeDeleted query parameter
