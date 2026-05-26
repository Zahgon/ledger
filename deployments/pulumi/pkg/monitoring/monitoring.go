package monitoring

import (
	"time"

	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type JaegerExporterArgs struct {
	Endpoint pulumix.Input[string]
	User     pulumix.Input[string]
	Password pulumix.Input[string]
}

type EndpointArgs struct {
	Endpoint pulumix.Input[string]
	Insecure pulumix.Input[bool]
	Mode     pulumix.Input[string]
}

type TracesArgs struct {
	Batch    pulumix.Input[bool]
	Exporter pulumix.Input[string]

	Jaeger *JaegerExporterArgs
	OTLP   *EndpointArgs
}

type MetricsArgs struct {
	PushInterval                pulumix.Input[*time.Duration]
	Runtime                     pulumix.Input[bool]
	MinimumReadMemStatsInterval pulumix.Input[*time.Duration]
	Exporter                    pulumix.Input[string]
	KeepInMemory                pulumix.Input[bool]

	OTLP *EndpointArgs
}

type Args struct {
	ResourceAttributes pulumix.Input[map[string]string]
	ServiceName        pulumix.Input[string]

	Traces  *TracesArgs
	Metrics *MetricsArgs
}

func (args *Args) SetDefaults() { _ = "STUB: not implemented"; return }

func (args *Args) GetEnvVars(ctx *pulumi.Context) corev1.EnvVarArray {
	_ = "STUB: not implemented"
	return *new(corev1.EnvVarArray)
}
