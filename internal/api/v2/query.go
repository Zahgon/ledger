package v2

import (
	"net/http"

	"github.com/formancehq/ledger/internal/controller/ledger"
)

func getCommandParameters[INPUT any](r *http.Request, input INPUT) ledger.Parameters[INPUT] {
	_ = "STUB: not implemented"
	return nil
}
