package storage

import (
	"github.com/pulumi/pulumi-aws/sdk/v6/go/aws/rds"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumix"
)

type RDSClusterCreateArgs struct {
	UseSubnetGroupName         pulumix.Input[string]
	MasterUsername             pulumix.Input[string]
	MasterPassword             pulumix.Input[string]
	SnapshotIdentifier         pulumix.Input[*string]
	PerformanceInsightsEnabled pulumix.Input[bool]
	InstanceClass              pulumix.Input[rds.InstanceType]
	Engine                     pulumix.Input[string]
	EngineVersion              pulumix.Input[string]
	RetainsOnDelete            bool
}

func (a *RDSClusterCreateArgs) SetDefaults() { _ = "STUB: not implemented"; return }

type RDSUseExistingClusterArgs struct {
	ClusterName    pulumix.Input[string]
	MasterPassword pulumix.Input[string]
}

func (a *RDSUseExistingClusterArgs) SetDefaults() { _ = "STUB: not implemented"; return }

type RDSPostMigrateSnapshotArgs struct {
	SnapshotIdentifier pulumix.Input[string]
	RetainsOnDelete    bool
}

type RDSDatabaseArgs struct {
	UseCluster          *RDSUseExistingClusterArgs
	CreateCluster       *RDSClusterCreateArgs
	PostMigrateSnapshot *RDSPostMigrateSnapshotArgs
	UseDBName           pulumi.String
}

func (a *RDSDatabaseArgs) SetDefaults() { _ = "STUB: not implemented"; return }

func (a RDSDatabaseArgs) setup(ctx *pulumi.Context, args factoryArgs, options ...pulumi.ResourceOption) (databaseComponent, error) {
	_ = "STUB: not implemented"
	return *new(databaseComponent), nil
}
