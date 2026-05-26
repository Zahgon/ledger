package provision

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/api"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/exporters"
)

type Component struct {
	pulumi.ResourceState
}

type LedgerConfigArgs struct {
	Bucket    string            `json:"bucket"`
	Metadata  map[string]string `json:"metadata"`
	Features  map[string]string `json:"features"`
	Exporters []string          `json:"exporters"`
}

type Args struct {
	ProvisionerVersion pulumix.Input[string]
	Ledgers            map[string]LedgerConfigArgs `json:"ledgers"`
}

type ComponentArgs struct {
	common.CommonArgs
	API       *api.Component
	Exporters *exporters.Component
	Args
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// core
