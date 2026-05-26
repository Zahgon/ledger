package clickhouse

import (
	"context"

	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type dsnProvider interface {
	GetDSN() pulumix.Output[string]
}

type componentFacade struct {
	cmp dsnProvider
}

func (e *componentFacade) GetConfig() pulumi.AnyOutput {
	_ = "STUB: not implemented"
	return *new(pulumi.AnyOutput)
}

func (b *componentFacade) GetDevBoxContainer(ctx context.Context) corev1.ContainerInput {
	_ = "STUB: not implemented"
	return *new(corev1.ContainerInput)
}

func newComponentFacade(cmp dsnProvider) *componentFacade { _ = "STUB: not implemented"; return nil }
