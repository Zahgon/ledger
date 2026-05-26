package v1

import (
	"net/http"
)

const (
	MaxPageSize     = 1000
	DefaultPageSize = 15

	QueryKeyCursor          = "cursor"
	QueryKeyBalanceOperator = "balanceOperator"
)

func getBalanceOperator(c *http.Request) string { _ = "STUB: not implemented"; return "" }
