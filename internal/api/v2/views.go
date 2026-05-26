package v2

import (
	"net/http"

	. "github.com/formancehq/go-libs/v5/pkg/types/collections"

	ledger "github.com/formancehq/ledger/internal"
)

const HeaderBigIntAsString = "Formance-Bigint-As-String"

type volumes ledger.Volumes

func (v volumes) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

type volumesByAssets ledger.VolumesByAssets

func (v volumesByAssets) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

type postCommitVolumes ledger.PostCommitVolumes

func (v postCommitVolumes) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type posting ledger.Posting

func (p posting) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

type postings []posting

type transaction ledger.Transaction

func (tx transaction) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func renderTransaction(r *http.Request, tx ledger.Transaction) any {
	_ = "STUB: not implemented"
	return *new(any)
}

type volumesWithBalanceByAssetByAccount ledger.VolumesWithBalanceByAssetByAccount

func (v volumesWithBalanceByAssetByAccount) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func renderVolumesWithBalances(r *http.Request, volumes ledger.VolumesWithBalanceByAssetByAccount) any {
	_ = "STUB: not implemented"
	return *new(any)
}

type account ledger.Account

func (v account) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func renderAccount(r *http.Request, v ledger.Account) any {
	_ = "STUB: not implemented"
	return *new(any)
}

func renderSchema(r *http.Request, v ledger.Schema) any {
	_ = "STUB: not implemented"
	return *new(any)
}

type balancesByAssets ledger.BalancesByAssets

func (v balancesByAssets) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func renderBalancesByAssets(r *http.Request, v ledger.BalancesByAssets) any {
	_ = "STUB: not implemented"
	return *new(any)
}

type createdTransaction ledger.CreatedTransaction

func (tx createdTransaction) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type revertedTransaction ledger.RevertedTransaction

func (tx revertedTransaction) MarshalJSON() ([]byte, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type log ledger.Log

func (l log) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func renderLog(r *http.Request, v ledger.Log) any { _ = "STUB: not implemented"; return *new(any) }

func needBigIntAsString(r *http.Request) bool { _ = "STUB: not implemented"; return false }
