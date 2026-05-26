package v2

import (
	"net/http"

	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

func readVolumes(paginationConfig storagecommon.PaginationConfig) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}

// Kept for compatibility with old version of the ledger
// the parameters used should bt pit and oot now
