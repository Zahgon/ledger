package replication

import (
	"context"

	"github.com/formancehq/ledger/internal/replication/grpc"
)

type GRPCServiceImpl struct {
	grpc.UnimplementedReplicationServer
	manager *Manager
}

func (srv GRPCServiceImpl) CreateExporter(ctx context.Context, request *grpc.CreateExporterRequest) (*grpc.CreateExporterResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) ListExporters(ctx context.Context, _ *grpc.ListExportersRequest) (*grpc.ListExportersResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) GetExporter(ctx context.Context, request *grpc.GetExporterRequest) (*grpc.GetExporterResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) UpdateExporter(ctx context.Context, request *grpc.UpdateExporterRequest) (*grpc.UpdateExporterResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) DeleteExporter(ctx context.Context, request *grpc.DeleteExporterRequest) (*grpc.DeleteExporterResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) ListPipelines(ctx context.Context, _ *grpc.ListPipelinesRequest) (*grpc.ListPipelinesResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) GetPipeline(ctx context.Context, request *grpc.GetPipelineRequest) (*grpc.GetPipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) CreatePipeline(ctx context.Context, request *grpc.CreatePipelineRequest) (*grpc.CreatePipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) DeletePipeline(ctx context.Context, request *grpc.DeletePipelineRequest) (*grpc.DeletePipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) StartPipeline(ctx context.Context, request *grpc.StartPipelineRequest) (*grpc.StartPipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) StopPipeline(ctx context.Context, request *grpc.StopPipelineRequest) (*grpc.StopPipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (srv GRPCServiceImpl) ResetPipeline(ctx context.Context, request *grpc.ResetPipelineRequest) (*grpc.ResetPipelineResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ grpc.ReplicationServer = (*GRPCServiceImpl)(nil)

func NewReplicationServiceImpl(runner *Manager) *GRPCServiceImpl {
	_ = "STUB: not implemented"
	return nil
}
