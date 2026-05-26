package exporters

import (
	"context"

	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	"github.com/formancehq/ledger/deployments/pulumi/pkg/common"
)

type ExporterComponent interface {
	GetConfig() pulumi.AnyOutput
	GetDevBoxContainer(context context.Context) corev1.ContainerInput
}

type Factory[CONFIG any] interface {
	Name() string
	Setup(ctx *pulumi.Context, args common.CommonArgs, config CONFIG, options []pulumi.ResourceOption) (ExporterComponent, error)
}

var exporterFactories = map[string]any{}

func RegisterExporterFactory[CONFIG any](exporter Factory[CONFIG]) {
	_ = "STUB: not implemented"
	return
}

func GetExporterConfig(name string) (any, error) { _ = "STUB: not implemented"; return *new(any), nil }
