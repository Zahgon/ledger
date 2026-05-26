package api

import (
	"time"

	appsv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apps/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/storage"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/worker"
)

type Args struct {
	ReplicaCount                     pulumix.Input[*int]
	GracePeriod                      pulumix.Input[time.Duration]
	BallastSizeInBytes               pulumix.Input[int]
	NumscriptCacheMaxCount           pulumix.Input[int]
	BulkMaxSize                      pulumix.Input[int]
	BulkParallel                     pulumix.Input[int]
	TerminationGracePeriodSeconds    pulumix.Input[*int]
	ExperimentalFeatures             pulumix.Input[bool]
	ExperimentalNumscriptInterpreter pulumix.Input[bool]
	ExperimentalExporters            pulumix.Input[bool]
}

func (args *Args) SetDefaults() { _ = "STUB: not implemented"; return }

type createDeploymentArgs struct {
	common.CommonArgs
	Args
	Database *storage.Component
	Worker   *worker.Component
}

func createDeployment(ctx *pulumi.Context, args createDeploymentArgs, resourceOptions ...pulumi.ResourceOption) (*appsv1.Deployment, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
