package storage

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type PostgresDatabaseArgs struct {
	URI     pulumix.Input[string]
	Install *PostgresInstallArgs
}

func (a PostgresDatabaseArgs) setup(ctx *pulumi.Context, args factoryArgs, options ...pulumi.ResourceOption) (databaseComponent, error) {
	_ = "STUB: not implemented"
	return *new(databaseComponent), nil
}

func (a *PostgresDatabaseArgs) SetDefaults() { _ = "STUB: not implemented"; return }
