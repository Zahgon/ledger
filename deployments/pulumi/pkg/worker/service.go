package worker

import (
	appsv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apps/v1"
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func createService(ctx *pulumi.Context, args ComponentArgs, deployment *appsv1.Deployment, opts ...pulumi.ResourceOption) (*corev1.Service, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
