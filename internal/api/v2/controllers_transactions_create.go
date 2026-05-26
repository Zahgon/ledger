package v2

import (
	"net/http"
)

func createTransaction(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// nodes(gfyrag): parameter 'force' initially sent using a query param
// while we still support the feature, we can also send the 'force' parameter
// in the request payload.
// it allows to leverage the feature on bulk endpoint
