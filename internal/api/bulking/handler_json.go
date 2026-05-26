package bulking

import (
	"net/http"

	"github.com/formancehq/go-libs/v5/pkg/transport/api"
)

type JsonBulkHandler struct {
	bulkMaxSize  int
	bulkElements []BulkElement
	receive      chan BulkElementResult
}

func (h *JsonBulkHandler) GetChannels(w http.ResponseWriter, r *http.Request) (Bulk, chan BulkElementResult, bool) {
	_ = "STUB: not implemented"
	return *new(Bulk), nil, false
}

func (h *JsonBulkHandler) Terminate(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func NewJSONBulkHandler(bulkMaxSize int) *JsonBulkHandler { _ = "STUB: not implemented"; return nil }

type jsonBulkHandlerFactory struct {
	bulkMaxSize int
}

func (j jsonBulkHandlerFactory) CreateBulkHandler() Handler {
	_ = "STUB: not implemented"
	return *new(Handler)
}

func NewJSONBulkHandlerFactory(bulkMaxSize int) HandlerFactory {
	_ = "STUB: not implemented"
	return *new(HandlerFactory)
}

var _ HandlerFactory = (*jsonBulkHandlerFactory)(nil)

func writeJSONResponse(w http.ResponseWriter, actions []string, results []BulkElementResult, error error) {
	_ = "STUB: not implemented"
	return
}

type ComposedErrorResponse struct {
	api.BaseResponse[[]APIResult]
	api.ErrorResponse
}
