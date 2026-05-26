package ledger

import (
	"encoding/json"

	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/types/time"
)

type ExporterConfiguration struct {
	Driver string          `json:"driver" bun:"driver"`
	Config json.RawMessage `json:"config" bun:"config"`
}

func NewExporterConfiguration(driver string, config json.RawMessage) ExporterConfiguration {
	_ = "STUB: not implemented"
	return *new(ExporterConfiguration)
}

type Exporter struct {
	bun.BaseModel `bun:"table:_system.exporters"`

	ID        string    `json:"id" bun:"id,pk"`
	CreatedAt time.Time `json:"createdAt" bun:"created_at"`
	ExporterConfiguration
}

func NewExporter(configuration ExporterConfiguration) Exporter {
	_ = "STUB: not implemented"
	return *new(Exporter)
}
