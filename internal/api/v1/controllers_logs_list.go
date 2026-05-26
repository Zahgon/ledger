package v1

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/query"
)

func buildGetLogsQuery(r *http.Request) query.Builder {
	_ = "STUB: not implemented"
	return *new(query.Builder)
}

func getLogs(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }
