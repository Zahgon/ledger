package v2

import (
	"net/http"

	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

func listTransactions(paginationConfig storagecommon.PaginationConfig) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
