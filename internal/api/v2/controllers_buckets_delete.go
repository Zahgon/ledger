package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/controller/system"
)

// deleteBucket constructs an HTTP handler that deletes the bucket specified by the "bucket" URL parameter.
// The handler invokes systemController.DeleteBucket with the request context; if deletion fails it responds with an internal server error, otherwise it responds with 204 No Content.
func deleteBucket(systemController system.Controller) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
