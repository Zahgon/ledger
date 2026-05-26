package api

import (
	"context"

	appsv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apps/v1"
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/storage"
	"github.com/formancehq/ledger/deployments/pulumi/pkg/worker"
)

type Component struct {
	pulumi.ResourceState

	Deployment *appsv1.Deployment
	Service    *corev1.Service
}

func (cmp *Component) GetDevBoxContainer(_ context.Context) corev1.ContainerInput {
	_ = "STUB: not implemented"
	return *new(corev1.ContainerInput)
}

type ComponentArgs struct {
	common.CommonArgs
	Args
	Storage *storage.Component
	Ingress *IngressArgs
	Worker  *worker.Component
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, opts ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
