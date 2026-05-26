package ledger

import (
	"encoding/json"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	"github.com/formancehq/ledger/internal/queries"
)

type QueryTemplates map[string]QueryTemplate

func (t QueryTemplates) Validate() error { _ = "STUB: not implemented"; return nil }

type QueryTemplateParams[Opts any] struct {
	PIT        *time.Time
	OOT        *time.Time
	Expand     []string
	Opts       Opts
	SortColumn string
	SortOrder  *paginate.Order
	PageSize   uint
}

func (p *QueryTemplateParams[Opts]) UnmarshalJSON(b []byte) error {
	_ = "STUB: not implemented"
	return nil
}

func unmarshalWithNumber(data []byte, v any) error { _ = "STUB: not implemented"; return nil }

func (q QueryTemplateParams[Opts]) Overwrite(others ...json.RawMessage) (*QueryTemplateParams[Opts], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type QueryTemplate struct {
	Description string                     `json:"description,omitempty"`
	Resource    queries.ResourceKind       `json:"resource"`
	Params      json.RawMessage            `json:"params,omitempty"`
	Vars        map[string]queries.VarDecl `json:"vars,omitempty"`
	Body        json.RawMessage            `json:"body,omitempty"`
}

// Validate a query template
func (q QueryTemplate) Validate() error {
	_ = "STUB: not implemented"
	// check resource validity
	return nil
}

// check if the params matches the resource

// validate variable declarations

// validate body

func checkForExtraFields(params json.RawMessage, resourceSpecificFields []string) error {
	_ = "STUB: not implemented"
	return nil
}
