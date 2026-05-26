package v2

import (
	"net/http"

	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

func listLogs(paginationConfig storagecommon.PaginationConfig) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
