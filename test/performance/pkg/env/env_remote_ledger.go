//go:build it

package env

import (
	"context"
	"net/http"
	"testing"

	ledgerclient "github.com/formancehq/ledger/pkg/client"
)

type RemoteLedgerEnvFactory struct {
	httpClient *http.Client
	ledgerURL  string
}

func (r *RemoteLedgerEnvFactory) Create(_ context.Context, _ *testing.B) Env {
	_ = "STUB: not implemented"
	return *new(Env)
}

var _ EnvFactory = (*RemoteLedgerEnvFactory)(nil)

func NewRemoteLedgerEnvFactory(httpClient *http.Client, ledgerURL string) *RemoteLedgerEnvFactory {
	_ = "STUB: not implemented"
	return nil
}

type RemoteLedgerEnv struct {
	client *ledgerclient.Formance
}

func (r *RemoteLedgerEnv) Client() *ledgerclient.Formance { _ = "STUB: not implemented"; return nil }

func (r *RemoteLedgerEnv) Stop(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func NewRemoteLedgerEnv(client *ledgerclient.Formance) *RemoteLedgerEnv {
	_ = "STUB: not implemented"
	return nil
}

var _ Env = (*RemoteLedgerEnv)(nil)
