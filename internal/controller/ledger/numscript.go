package ledger

import (
	ledger "github.com/formancehq/ledger/internal"
)

type variable struct {
	name  string
	value string
}

func TxToScriptData(txData ledger.TransactionData, allowUnboundedOverdrafts bool) RunScript {
	_ = "STUB: not implemented"
	return *new(RunScript)
}
