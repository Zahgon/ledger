package v2

import (
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/authn/jwt"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	"github.com/formancehq/ledger/internal/api/bulking"
	systemcontroller "github.com/formancehq/ledger/internal/controller/system"
	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

// NewRouter creates a chi.Router configured with the v2 HTTP API routes for the ledger service.
// It registers authentication-protected top-level endpoints (including /_info), an "/_" group
// that may expose exporter management and bucket operations, ledger-scoped routes (ledger creation,
// metadata, and nested ledger subroutes such as bulk operations, info, stats, pipelines when
// enabled, logs, accounts, transactions, aggregated balances, and volumes), and applies tracing
// attributes for the selected ledger on ledger-scoped requests.
// The behavior of tracing, bulking, bulk handler factories, pagination, and whether exporter-related
// endpoints are mounted is controlled via RouterOption arguments.
func NewRouter(
	systemController systemcontroller.Controller,
	authenticator jwt.Authenticator,
	version string,
	opts ...RouterOption,
) chi.Router {
	_ = "STUB: not implemented"
	return *new(chi.Router)
}

type routerOptions struct {
	tracer               trace.Tracer
	bulkerFactory        bulking.BulkerFactory
	bulkHandlerFactories map[string]bulking.HandlerFactory
	paginationConfig     storagecommon.PaginationConfig
	exporters            bool
}

type RouterOption func(ro *routerOptions)

func WithTracer(tracer trace.Tracer) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithBulkHandlerFactories(bulkHandlerFactories map[string]bulking.HandlerFactory) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithBulkerFactory(bulkerFactory bulking.BulkerFactory) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithPaginationConfig(paginationConfig storagecommon.PaginationConfig) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithExporters(v bool) RouterOption { _ = "STUB: not implemented"; return *new(RouterOption) }

func WithDefaultBulkHandlerFactories(bulkMaxSize int) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

var defaultRouterOptions = []RouterOption{
	WithTracer(nooptracer.Tracer{}),
	WithBulkerFactory(bulking.NewDefaultBulkerFactory()),
	WithDefaultBulkHandlerFactories(100),
	WithPaginationConfig(storagecommon.PaginationConfig{
		DefaultPageSize: paginate.QueryDefaultPageSize,
		MaxPageSize:     paginate.MaxPageSize,
	}),
}
