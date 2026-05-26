package v2

import (
	"net/http"

	systemcontroller "github.com/formancehq/ledger/internal/controller/system"
)

type PipelineConfiguration struct {
	ExporterID string `json:"exporterID"`
}

func createPipeline(systemController systemcontroller.Controller) func(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return nil
}
