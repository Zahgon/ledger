package storage

import (
	"context"
	"time"

	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"

	. "github.com/formancehq/ledger/deployments/pulumi/pkg/common"
	. "github.com/formancehq/ledger/deployments/pulumi/pkg/utils"
)

type ConnectivityDatabaseArgs struct {
	AWSEnableIAM    pulumix.Input[bool]
	MaxIdleConns    pulumix.Input[*int]
	MaxOpenConns    pulumix.Input[*int]
	ConnMaxIdleTime pulumix.Input[*time.Duration]
	Options         pulumix.Output[map[string]string]
}

type databaseComponent interface {
	pulumi.ComponentResource

	GetEndpoint() pulumix.Input[string]
	GetUsername() pulumix.Input[string]
	GetPassword() pulumix.Input[string]
	GetPort() pulumix.Input[int]
	GetOptions() pulumix.Input[map[string]string]
	GetDatabase() pulumix.Input[string]
}

type databaseWithOwnedServiceComponent interface {
	GetService() *corev1.Service
}

type factoryArgs struct {
	CommonArgs
	Migrated pulumix.Input[string]
}

type databaseComponentFactory interface {
	setup(ctx *pulumi.Context, args factoryArgs, options ...pulumi.ResourceOption) (databaseComponent, error)
}

type Service struct {
	Annotations pulumix.Input[map[string]string]
}

type Args struct {
	Postgres                 *PostgresDatabaseArgs
	RDS                      *RDSDatabaseArgs
	ConnectivityDatabaseArgs ConnectivityDatabaseArgs
	DisableUpgrade           pulumix.Input[bool]
	Service                  Service
}

func (args *Args) SetDefaults() { _ = "STUB: not implemented"; return }

type ComponentArgs struct {
	CommonArgs CommonArgs
	Args
}

func (args *ComponentArgs) SetDefaults() { _ = "STUB: not implemented"; return }

type Component struct {
	pulumi.ResourceState

	ConnectivityDatabaseArgs
	DatabaseComponent databaseComponent
	Credentials       *corev1.Secret
	Service           *corev1.Service
}

func (cmp *Component) GetEnvVars() corev1.EnvVarArray {
	_ = "STUB: not implemented"
	return *new(corev1.EnvVarArray)
}

func (cmp *Component) GetDevBoxContainer(ctx context.Context) corev1.ContainerInput {
	_ = "STUB: not implemented"
	return *new(corev1.ContainerInput)
}

func NewComponent(ctx *pulumi.Context, name string, args ComponentArgs, options ...pulumi.ResourceOption) (*Component, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
