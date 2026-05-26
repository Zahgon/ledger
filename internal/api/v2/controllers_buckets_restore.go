package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/controller/system"
)

// restoreBucket returns an HTTP handler that restores the bucket identified by the URL parameter "bucket".
// It invokes the provided system.Controller's RestoreBucket with the request context and the extracted bucket name.
// On success it responds with HTTP 204 No Content; on failure it writes an internal server error response.
func restoreBucket(systemController system.Controller) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
