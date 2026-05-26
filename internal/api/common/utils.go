package common

import (
	"net/http"
)

func WithBody[V any](w http.ResponseWriter, r *http.Request, fn func(v V)) {
	_ = "STUB: not implemented"
	return
}
