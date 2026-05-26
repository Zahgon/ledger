package v1

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/query"

	ledger "github.com/formancehq/ledger/internal"
)

type accountWithVolumesAndBalances ledger.Account

func (a accountWithVolumesAndBalances) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func buildAccountsFilterQuery(r *http.Request) (query.Builder, error) {
	_ = "STUB: not implemented"
	return *new(query.Builder), nil
}
