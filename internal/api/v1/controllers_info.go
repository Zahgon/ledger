package v1

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"
)

type Info struct {
	Name    string      `json:"name"`
	Storage StorageInfo `json:"storage"`
}

type StorageInfo struct {
	Migrations []migrations.Info `json:"migrations"`
}

func getLedgerInfo(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }
