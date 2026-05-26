package exporters

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
)

type ExporterArgs struct {
	Driver string
	Config any
}

type Args struct {
	Exporters map[string]ExporterArgs
}

type Exporter struct {
	Driver    string
	Component ExporterComponent
}

type Component struct {
	pulumi.ResourceState

	Exporters map[string]Exporter
}

type ComponentArgs struct {
	common.CommonArgs
	Args
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
