package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/controller/system"
)

func readLedger(b system.Controller) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
