package api

import (
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	networkingv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/networking/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
)

type IngressArgs struct {
	Host    pulumix.Input[string]
	Secret  pulumix.Input[*string]
	Service *corev1.Service
}

type createIngressArgs struct {
	common.CommonArgs
	IngressArgs
}

func createIngress(ctx *pulumi.Context, args createIngressArgs, opts ...pulumi.ResourceOption) (*networkingv1.Ingress, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
