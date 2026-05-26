package storage

import (
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	helm "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/helm/v4"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type PostgresDatabaseComponent struct {
	pulumi.ResourceState

	Username pulumix.Output[string]
	Password pulumix.Output[string]

	Chart     *helm.Chart
	Service   *corev1.Service
	Namespace pulumix.Input[string]
}

func (cmp *PostgresDatabaseComponent) GetDatabase() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetService() *corev1.Service {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetOptions() pulumix.Input[map[string]string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetEndpoint() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetUsername() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetPassword() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *PostgresDatabaseComponent) GetPort() pulumix.Input[int] {
	_ = "STUB: not implemented"
	return nil
}

type PostgresInstallArgs struct {
	Username     pulumix.Input[string]
	Password     pulumix.Input[string]
	ChartVersion pulumix.Input[string]
}

func (args *PostgresInstallArgs) SetDefaults() { _ = "STUB: not implemented"; return }

type PostgresComponentArgs struct {
	Namespace pulumix.Input[string]
	PostgresInstallArgs
}

func newPostgresComponent(ctx *pulumi.Context, name string, args *PostgresComponentArgs, opts ...pulumi.ResourceOption) (*PostgresDatabaseComponent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// select not headless service

var _ databaseComponent = (*PostgresDatabaseComponent)(nil)
var _ databaseWithOwnedServiceComponent = (*PostgresDatabaseComponent)(nil)
