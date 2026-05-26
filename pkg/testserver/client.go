package testserver

import (
	"github.com/formancehq/go-libs/v5/pkg/testing/deferred"
	"github.com/formancehq/go-libs/v5/pkg/testing/testservice"

	ledgerclient "github.com/formancehq/ledger/pkg/client"
)

func Client(srv *testservice.Service) *ledgerclient.Formance { _ = "STUB: not implemented"; return nil }

func DeferClient(srv *deferred.Deferred[*testservice.Service]) *deferred.Deferred[*ledgerclient.Formance] {
	_ = "STUB: not implemented"
	return nil
}
