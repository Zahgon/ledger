package generate

import (
	"context"

	"github.com/formancehq/ledger/internal/api/bulking"
	"github.com/formancehq/ledger/pkg/client"
	"github.com/formancehq/ledger/pkg/client/models/components"
)

type Action struct {
	Elements []bulking.BulkElement
}

func (r Action) Apply(ctx context.Context, client *client.V2, l string) ([]components.V2BulkElementResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type NextOptions struct {
	Globals map[string]any
}

type NextOption func(options *NextOptions)

func WithNextGlobals(globals map[string]any) NextOption {
	_ = "STUB: not implemented"
	return *new(NextOption)
}

type Generator struct {
	next func(int, ...NextOption) (*Action, error)
}

func (g *Generator) Next(iteration int, options ...NextOption) (*Action, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewGenerator(script string, opts ...Option) (*Generator, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

type config struct {
	globals  map[string]any
	rootPath string
}

type Option func(*config)

func WithGlobals(globals map[string]any) Option { _ = "STUB: not implemented"; return *new(Option) }

func WithRootPath(path string) Option { _ = "STUB: not implemented"; return *new(Option) }
