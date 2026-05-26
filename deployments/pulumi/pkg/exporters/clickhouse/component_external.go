package clickhouse

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type externalComponent struct {
	pulumi.ResourceState

	DSN pulumix.Output[string]
}

func (e *externalComponent) GetDSN() pulumix.Output[string] { _ = "STUB: not implemented"; return nil }

type externalComponentArgs struct {
	DSN pulumi.String
}

func newExternalComponent(ctx *pulumi.Context, name string, args externalComponentArgs, opts ...pulumi.ResourceOption) (*externalComponent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ dsnProvider = (*externalComponent)(nil)
