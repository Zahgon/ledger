package v2

import (
	"net/http"
)

func importLogs(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Block on the import goroutine's result — it is
// authoritative once the stream is closed.
