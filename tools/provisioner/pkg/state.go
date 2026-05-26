package provisionner

import . "github.com/formancehq/go-libs/v5/pkg/types/collections"

type ExporterState struct {
	ID     string         `yaml:"id"`
	Config ExporterConfig `yaml:"config"`
}

type LedgerState struct {
	Config LedgerConfig `yaml:"config"`

	// Map the exporter name to the pipeline id
	Exporters map[string]string `yaml:"exporters"`
}

func (state *LedgerState) removeExporterBinding(exporterName string) {
	_ = "STUB: not implemented"
	return
}

type State struct {
	Ledgers   map[string]*LedgerState   `yaml:"ledgers"`
	Exporters map[string]*ExporterState `yaml:"exporters"`
}

func (s *State) setDefaults() { _ = "STUB: not implemented"; return }

func (s *State) removeExporter(name string) { _ = "STUB: not implemented"; return }

func newState() State { _ = "STUB: not implemented"; return *new(State) }
