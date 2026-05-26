package bulking

import (
	"net/http"
)

type JSONStreamBulkHandler struct {
	channel    Bulk
	terminated chan struct{}
	receive    chan BulkElementResult
	results    []BulkElementResult
	actions    []string
	err        error
}

func (h *JSONStreamBulkHandler) GetChannels(_ http.ResponseWriter, r *http.Request) (Bulk, chan BulkElementResult, bool) {
	_ = "STUB: not implemented"
	return *new(Bulk), nil, false
}

func (h *JSONStreamBulkHandler) Terminate(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func NewJSONStreamBulkHandler() *JSONStreamBulkHandler { _ = "STUB: not implemented"; return nil }

type JSONStreamBulkHandlerFactory struct{}

func (j JSONStreamBulkHandlerFactory) CreateBulkHandler() Handler {
	_ = "STUB: not implemented"
	return *new(Handler)
}

func NewJSONStreamBulkHandlerFactory() HandlerFactory {
	_ = "STUB: not implemented"
	return *new(HandlerFactory)
}

var _ HandlerFactory = (*JSONStreamBulkHandlerFactory)(nil)
