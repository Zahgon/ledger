package v1

import (
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/authn/jwt"

	"github.com/formancehq/ledger/internal/controller/system"
)

func NewRouter(
	systemController system.Controller,
	authenticator jwt.Authenticator,
	version string,
	debug bool,
	opts ...RouterOption,
) chi.Router {
	_ = "STUB: not implemented"
	return *new(chi.Router)
}

// LedgerController

// AccountController

// TransactionController

type routerOptions struct {
	tracer trace.Tracer
}

type RouterOption func(ro *routerOptions)

func WithTracer(tracer trace.Tracer) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

var defaultRouterOptions = []RouterOption{
	WithTracer(nooptracer.Tracer{}),
}
