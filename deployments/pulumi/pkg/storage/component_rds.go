package storage

import (
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/rds"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type RDSComponentArgs struct {
	CreateCluster *RDSClusterCreateArgs
	Database      pulumix.Input[string]
}

type RDSDatabaseComponent struct {
	pulumi.ResourceState

	Cluster        *rds.Cluster
	Instance       *rds.ClusterInstance
	Database       pulumix.Input[string]
	MasterUsername pulumix.Input[string]
	MasterPassword pulumix.Input[string]
}

func (r *RDSDatabaseComponent) GetOptions() pulumix.Input[map[string]string] {
	_ = "STUB: not implemented"
	return nil
}

func (r *RDSDatabaseComponent) GetEndpoint() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (r *RDSDatabaseComponent) GetUsername() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (r *RDSDatabaseComponent) GetPassword() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (r *RDSDatabaseComponent) GetDatabase() pulumix.Input[string] {
	_ = "STUB: not implemented"
	return nil
}

func (r *RDSDatabaseComponent) GetPort() pulumix.Input[int] { _ = "STUB: not implemented"; return nil }

func newRDSDatabaseComponent(ctx *pulumi.Context, args *RDSComponentArgs, opts ...pulumi.ResourceOption) (*RDSDatabaseComponent, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Ignore these changes to avoid recreating the cluster on stack rename

var _ databaseComponent = (*RDSDatabaseComponent)(nil)
