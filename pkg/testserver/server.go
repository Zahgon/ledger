package testserver

import (
	"time"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/connect"
	"github.com/formancehq/go-libs/v5/pkg/testing/deferred"
	"github.com/formancehq/go-libs/v5/pkg/testing/testservice"
)

func GetTestServerOptions(postgresConnectionOptions *deferred.Deferred[connect.ConnectionOptions]) testservice.Option {
	_ = "STUB: not implemented"
	return *new(testservice.Option)
}

func NewTestServer(postgresConnectionOptions *deferred.Deferred[connect.ConnectionOptions], options ...testservice.Option) *testservice.Service {
	_ = "STUB: not implemented"
	return nil
}

func ExperimentalFeaturesInstrumentation() testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalExportersInstrumentation() testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalEnableWorker() testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalNumscriptRewriteInstrumentation() testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func MaxPageSizeInstrumentation(size uint64) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func DefaultPageSizeInstrumentation(size uint64) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalPipelinesPushRetryPeriodInstrumentation(duration time.Duration) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalPipelinesPullIntervalInstrumentation(duration time.Duration) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func ExperimentalPipelinesSyncPeriodInstrumentation(duration time.Duration) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func GRPCAddressInstrumentation(addr string) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

func WorkerAddressInstrumentation(addr *deferred.Deferred[string]) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

// AuthInstrumentation enables authentication for testing
// This is used for integration tests to verify authentication works correctly
// The auth module from go-libs uses flags declared in auth/cli.go:
// - auth-enabled: Enable auth
// - auth-issuer: Issuer URL
// - auth-check-scopes: Check scopes
// - auth-service: Service name
func AuthInstrumentation(issuer *deferred.Deferred[string]) testservice.InstrumentationFunc {
	_ = "STUB: not implemented"
	return *new(testservice.InstrumentationFunc)
}

// Enable auth

// Set issuer

// Enable scope checking

// Set service name
