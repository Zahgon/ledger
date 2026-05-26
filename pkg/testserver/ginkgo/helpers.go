package ginkgo

import (
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/connect"
	"github.com/formancehq/go-libs/v5/pkg/testing/deferred"
	"github.com/formancehq/go-libs/v5/pkg/testing/testservice"
	. "github.com/formancehq/go-libs/v5/pkg/testing/testservice/ginkgo"
)

func DeferTestServer(postgresConnectionOptions *deferred.Deferred[connect.ConnectionOptions], options ...testservice.Option) *deferred.Deferred[*testservice.Service] {
	_ = "STUB: not implemented"
	return nil
}

func DeferTestWorker(postgresConnectionOptions *deferred.Deferred[connect.ConnectionOptions], options ...testservice.Option) *deferred.Deferred[*testservice.Service] {
	_ = "STUB: not implemented"
	return nil
}
