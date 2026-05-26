package api

import (
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/metric"
	noopmetrics "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/authn/jwt"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	"github.com/formancehq/ledger/internal/api/bulking"
	"github.com/formancehq/ledger/internal/controller/system"
	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

// todo: refine textual errors
func NewRouter(
	systemController system.Controller,
	authenticator jwt.Authenticator,
	publisher message.Publisher,
	version string,
	debug bool,
	opts ...RouterOption,
) chi.Router {
	_ = "STUB: not implemented"
	return *new(chi.Router)
}

// we don't recover http.ErrAbortHandler so the response
// to the client is aborted, this should not be logged

type routerOptions struct {
	tracer           trace.Tracer
	meterProvider    metric.MeterProvider
	bulkMaxSize      int
	bulkerFactory    bulking.BulkerFactory
	paginationConfig storagecommon.PaginationConfig
	exporters        bool
}

type RouterOption func(ro *routerOptions)

func WithTracer(tracer trace.Tracer) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithBulkMaxSize(bulkMaxSize int) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithBulkerFactory(bf bulking.BulkerFactory) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithPaginationConfiguration(paginationConfig storagecommon.PaginationConfig) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

func WithExporters(v bool) RouterOption { _ = "STUB: not implemented"; return *new(RouterOption) }

func WithMeterProvider(mp metric.MeterProvider) RouterOption {
	_ = "STUB: not implemented"
	return *new(RouterOption)
}

var defaultRouterOptions = []RouterOption{
	WithTracer(nooptracer.Tracer{}),
	WithMeterProvider(noopmetrics.MeterProvider{}),
	WithBulkMaxSize(DefaultBulkMaxSize),
	WithPaginationConfiguration(storagecommon.PaginationConfig{
		MaxPageSize:     paginate.MaxPageSize,
		DefaultPageSize: paginate.QueryDefaultPageSize,
	}),
}

const DefaultBulkMaxSize = 100
