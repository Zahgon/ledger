package drivers

import (
	"context"
	"encoding/json"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
)

// Registry holds all available drivers
// It implements Factory
type Registry struct {
	constructors map[string]any
	logger       logging.Logger
	store        Store
}

func (c *Registry) RegisterDriver(name string, constructor any) { _ = "STUB: not implemented"; return }

func (c *Registry) registerDriver(name string, constructor any) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *Registry) extractConfigType(constructor any) any {
	_ = "STUB: not implemented"
	return *new(any)
}

func (c *Registry) Create(ctx context.Context, id string) (Driver, json.RawMessage, error) {
	_ = "STUB: not implemented"
	return *new(Driver), *new(json.RawMessage), nil
}

func (c *Registry) GetConfigType(driverName string) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func (c *Registry) ValidateConfig(driverName string, rawDriverConfig json.RawMessage) error {
	_ = "STUB: not implemented"
	return nil
}

func NewRegistry(logger logging.Logger, store Store) *Registry {
	_ = "STUB: not implemented"
	return nil
}

var _ Factory = (*Registry)(nil)
