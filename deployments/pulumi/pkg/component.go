package ledger

import (
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/api"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/devbox"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/exporters"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/generator"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/provision"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/storage"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/worker"
)

type ComponentArgs struct {
	common.CommonArgs
	Timeout       pulumix.Input[int]
	InstallDevBox pulumix.Input[bool]
	Storage       storage.Args
	Ingress       *api.IngressArgs
	API           api.Args
	Exporters     exporters.Args
	Worker        worker.Args
	Provision     provision.Args
	Generator     *generator.Args
}

func (args *ComponentArgs) SetDefaults() { _ = "STUB: not implemented"; return }

type Component struct {
	pulumi.ResourceState

	API       *api.Component
	Worker    *worker.Component
	Storage   *storage.Component
	Namespace *corev1.Namespace
	Devbox    *devbox.Component
	Exporters *exporters.Component
	Provision *provision.Component
	Generator *generator.Component
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// todo: need to add on options to retains on delete
// otherwise, even if the retains on delete option is set on the installed resources,
// the pulumi will still delete the resources

// don't depend on storage since it includes migrations
// we just need the database to be up, migrations will be run in background
// we also need to have credentials ready for the API and Worker
