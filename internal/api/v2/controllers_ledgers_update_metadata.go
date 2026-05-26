package v2

import (
	"net/http"

	systemcontroller "github.com/formancehq/ledger/internal/controller/system"
)

func updateLedgerMetadata(systemController systemcontroller.Controller) http.HandlerFunc {
	_ = "STUB: not implemented"
	return *new(http.HandlerFunc)
}
