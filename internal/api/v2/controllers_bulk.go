package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/api/bulking"
)

func bulkHandler(bulkerFactory bulking.BulkerFactory, bulkHandlerFactories map[string]bulking.HandlerFactory) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
