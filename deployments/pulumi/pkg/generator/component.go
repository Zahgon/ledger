package generator

import (
	"time"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/api"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type Component struct {
	pulumi.ResourceState
}

type LedgerConfiguration struct {
	UntilLogID        pulumix.Input[uint]
	Script            pulumix.Input[string]
	VUs               pulumix.Input[int]
	HTTPClientTimeout pulumix.Input[time.Duration]
	ScriptFromFile    pulumix.Input[string]
	SkipAwait         pulumix.Input[bool]
}

func (a *LedgerConfiguration) SetDefaults() { _ = "STUB: not implemented"; return }

type Args struct {
	GeneratorVersion pulumix.Input[string]
	Ledgers          map[string]LedgerConfiguration
}

func (a *Args) SetDefaults() { _ = "STUB: not implemented"; return }

type ComponentArgs struct {
	common.CommonArgs
	Args
	API *api.Component
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
