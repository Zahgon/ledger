package common

import (
	"github.com/formancehq/ledger/deployments/pulumi/pkg/monitoring"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/utils"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type CommonArgs struct {
	utils.ImageConfiguration
	Namespace       pulumix.Input[string]
	Monitoring      *monitoring.Args
	ImagePullPolicy pulumix.Input[string]
	Debug           pulumix.Input[bool]
}

func (args *CommonArgs) SetDefaults() { _ = "STUB: not implemented"; return }
