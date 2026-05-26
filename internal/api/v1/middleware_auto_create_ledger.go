package v1

import (
	"net/http"

	"go.opentelemetry.io/otel/trace"

	"github.com/formancehq/ledger/internal/controller/system"
)

func autoCreateMiddleware(backend system.Controller, tracer trace.Tracer) func(handler http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}
