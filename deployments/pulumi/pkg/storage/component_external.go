package storage

import (
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type externalDatabaseComponent struct {
	pulumi.ResourceState

	Endpoint pulumix.Input[string]
	Username pulumix.Input[string]
	Password pulumix.Input[string]
	Port     pulumix.Input[int]
	Options  pulumix.Input[map[string]string]
	Database pulumix.Input[string]
}

func (cmp *externalDatabaseComponent) GetEndpoint() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *externalDatabaseComponent) GetUsername() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *externalDatabaseComponent) GetPassword() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *externalDatabaseComponent) GetPort() pulumix.Input[int] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *externalDatabaseComponent) GetOptions() pulumix.Input[map[string]string] {
	_ = "STUB: not implemented"
	return nil
}

func (cmp *externalDatabaseComponent) GetDatabase() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

type ExternalDatabaseComponentArgs struct {
	Endpoint pulumix.Input[string]
	Username pulumix.Input[string]
	Password pulumix.Input[string]
	Port     pulumix.Input[int]
	Options  pulumix.Input[map[string]string]
	Database pulumix.Input[string]
}

func newExternalDatabaseComponent(ctx *pulumi.Context, name string, args ExternalDatabaseComponentArgs, opts ...pulumi.ResourceOption) (*externalDatabaseComponent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ databaseComponent = (*externalDatabaseComponent)(nil)
