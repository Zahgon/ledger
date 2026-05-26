package testserver

import (
	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/pkg/client/models/components"
)

func ConvertSDKTxToCoreTX(tx *components.V2Transaction) ledger.Transaction {
	_ = "STUB: not implemented"
	return *new(ledger.Transaction)
}

func ConvertSDKPostCommitVolumesToCorePostCommitVolumes(volumes map[string]map[string]components.V2Volume) ledger.PostCommitVolumes {
	_ = "STUB: not implemented"
	return *new(ledger.PostCommitVolumes)
}

func ConvertSDKPostingToCorePosting(p components.V2Posting) ledger.Posting {
	_ = "STUB: not implemented"
	return *new(ledger.Posting)
}
