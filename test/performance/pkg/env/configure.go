//go:build it

package env

import (
	"flag"
	"net/http"
)

var (
	authClientIDFlag     string
	authClientSecretFlag string

	// targeting a stack
	stackURLFlag string

	// targeting a ledger
	authIssuerURLFlag string
	ledgerURLFlag     string

	Factory EnvFactory
)

func init() {
	flag.StringVar(&stackURLFlag, "stack.url", "", "Stack URL")
	flag.StringVar(&authClientIDFlag, "client.id", "", "Client ID")
	flag.StringVar(&authClientSecretFlag, "client.secret", "", "Client secret")
	flag.StringVar(&ledgerURLFlag, "ledger.url", "", "Ledger url")
	flag.StringVar(&authIssuerURLFlag, "auth.url", "", "Auth url (ignored if --stack.url is specified)")
}

func GetHTTPClient() *http.Client { _ = "STUB: not implemented"; return nil }

func Start() { _ = "STUB: not implemented"; return }
