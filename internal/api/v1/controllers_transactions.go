package v1

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/query"

	ledger "github.com/formancehq/ledger/internal"
)

func mapTransactionToV1(tx ledger.Transaction) any { _ = "STUB: not implemented"; return *new(any) }

func buildGetTransactionsQuery(r *http.Request) query.Builder {
	_ = "STUB: not implemented"
	return *new(query.Builder)
}

// Support both startTime (new) and start_time (deprecated) parameters

// fallback to deprecated parameter

// Support both endTime (new) and end_time (deprecated) parameters

// fallback to deprecated parameter
