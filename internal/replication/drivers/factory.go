package drivers

import (
	"context"
	"encoding/json"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"
)

//go:generate mockgen -source factory.go -destination factory_generated.go -package drivers . Factory
type Factory interface {
	// Create can return following errors:
	// * ErrExporterNotFound
	Create(ctx context.Context, id string) (Driver, json.RawMessage, error)
}

type DriverFactoryWithBatching struct {
	underlying Factory
	logger     logging.Logger
}

func (c *DriverFactoryWithBatching) Create(ctx context.Context, id string) (Driver, json.RawMessage, error) {
	_ = "STUB: not implemented"
	return *new(Driver), *new(json.RawMessage), nil
}

var _ Factory = (*DriverFactoryWithBatching)(nil)

func NewWithBatchingDriverFactory(underlying Factory, logger logging.Logger) *DriverFactoryWithBatching {
	_ = "STUB: not implemented"
	return nil
}
