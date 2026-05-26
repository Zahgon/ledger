package v2

import (
	"net/http"

	systemcontroller "github.com/formancehq/ledger/internal/controller/system"
)

func createLedger(systemController systemcontroller.Controller) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
