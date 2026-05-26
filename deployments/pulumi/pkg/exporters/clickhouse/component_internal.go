package clickhouse

import (
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	helm "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/helm/v4"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
)

type internalComponent struct {
	pulumi.ResourceState

	DSN     pulumix.Output[string]
	Chart   *helm.Chart
	Service *corev1.Service
}

func (e *internalComponent) GetDSN() pulumix.Output[string] { _ = "STUB: not implemented"; return nil }

type internalComponentArgs struct {
	common.CommonArgs
	Config          pulumi.MapInput
	RetainsOnDelete bool
}

func newInternalComponent(ctx *pulumi.Context, name string, args internalComponentArgs, opts ...pulumi.ResourceOption) (*internalComponent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// see https://github.com/pulumi/pulumi-kubernetes/issues/3065

// Add sane default for development

// find the first service with a cluster ip address

var _ dsnProvider = (*internalComponent)(nil)
