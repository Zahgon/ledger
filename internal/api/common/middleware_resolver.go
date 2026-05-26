package common

import (
	"net/http"

	"go.opentelemetry.io/otel/trace"

	"github.com/formancehq/ledger/internal/controller/system"
)

const (
	ErrOutdatedSchema = "OUTDATED_SCHEMA"
)

func LedgerMiddleware(
	backend system.Controller,
	resolver func(*http.Request) string,
	tracer trace.Tracer,
	excludePathFromSchemaCheck ...string,
) func(handler http.Handler) http.Handler {
	_ = "STUB: not implemented"
	return nil
}

//nolint:staticcheck
