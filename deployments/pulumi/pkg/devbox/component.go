package devbox

import (
	appsv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apps/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/api"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/exporters"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/storage"
)

type Component struct {
	pulumi.ResourceState
	Deployment *appsv1.Deployment
}

type ComponentArgs struct {
	common.CommonArgs
	Storage   *storage.Component
	API       *api.Component
	Exporters *exporters.Component
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
