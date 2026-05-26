package bulking

import (
	"net/http"
)

type TextStreamBulkHandler struct {
	channel    Bulk
	terminated chan struct{}
	receive    chan BulkElementResult
	results    []BulkElementResult
	actions    []string
	err        error
}

func (h *TextStreamBulkHandler) GetChannels(_ http.ResponseWriter, r *http.Request) (Bulk, chan BulkElementResult, bool) {
	_ = "STUB: not implemented"
	return *new(Bulk), nil, false
}

// stream terminated

func (h *TextStreamBulkHandler) Terminate(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func NewTextStreamBulkHandler() *TextStreamBulkHandler { _ = "STUB: not implemented"; return nil }

type textStreamBulkHandlerFactory struct{}

func (j textStreamBulkHandlerFactory) CreateBulkHandler() Handler {
	_ = "STUB: not implemented"
	return *new(Handler)
}

func NewTextStreamBulkHandlerFactory() HandlerFactory {
	_ = "STUB: not implemented"
	return *new(HandlerFactory)
}

var _ HandlerFactory = (*textStreamBulkHandlerFactory)(nil)
