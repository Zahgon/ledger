package clickhouse

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/exporters"
)

type InstallConfiguration struct {
	Configuration   map[string]any `json:"configuration" yaml:"configuration"`
	RetainsOnDelete bool           `json:"retains-on-delete" yaml:"retains-on-delete"`
}

type Configuration struct {
	DSN     string                `json:"dsn" yaml:"dsn"`
	Install *InstallConfiguration `json:"install" yaml:"install"`
}

type Factory struct{}

func (f Factory) Name() string { _ = "STUB: not implemented"; return "" }

func (f Factory) Setup(ctx *pulumi.Context, args common.CommonArgs, config Configuration, options []pulumi.ResourceOption) (exporters.ExporterComponent, error) {
	_ = "STUB: not implemented"
	return *new(exporters.ExporterComponent), nil
}

var _ exporters.Factory[Configuration] = (*Factory)(nil)

func init() {
	exporters.RegisterExporterFactory(Factory{})
}
