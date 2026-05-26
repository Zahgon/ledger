package replication

import (
	"context"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	. "github.com/formancehq/go-libs/v5/pkg/types/collections"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/controller/system"
	"github.com/formancehq/ledger/internal/replication/grpc"
)

type ThroughGRPCBackend struct {
	client grpc.ReplicationClient
}

func (t ThroughGRPCBackend) ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) CreateExporter(ctx context.Context, configuration ledger.ExporterConfiguration) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) UpdateExporter(ctx context.Context, id string, configuration ledger.ExporterConfiguration) error {
	_ = "STUB: not implemented"
	return nil
}

func (t ThroughGRPCBackend) DeleteExporter(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (t ThroughGRPCBackend) GetExporter(ctx context.Context, id string) (*ledger.Exporter, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) CreatePipeline(ctx context.Context, pipelineConfiguration ledger.PipelineConfiguration) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (t ThroughGRPCBackend) DeletePipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (t ThroughGRPCBackend) StartPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (t ThroughGRPCBackend) ResetPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

func (t ThroughGRPCBackend) StopPipeline(ctx context.Context, id string) error {
	_ = "STUB: not implemented"
	return nil
}

var _ system.ReplicationBackend = (*ThroughGRPCBackend)(nil)

func NewThroughGRPCBackend(client grpc.ReplicationClient) *ThroughGRPCBackend {
	_ = "STUB: not implemented"
	return nil
}
