package replication

import (
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/replication/grpc"
)

func mapExporter(exporter ledger.Exporter) *grpc.Exporter { _ = "STUB: not implemented"; return nil }

func mapPipelineConfiguration(cfg ledger.PipelineConfiguration) *grpc.PipelineConfiguration {
	_ = "STUB: not implemented"
	return nil
}

func mapPipelineConfigurationFromGRPC(cfg *grpc.PipelineConfiguration) ledger.PipelineConfiguration {
	_ = "STUB: not implemented"
	return *new(ledger.PipelineConfiguration)
}

func mapPipeline(pipeline ledger.Pipeline) *grpc.Pipeline { _ = "STUB: not implemented"; return nil }

func mapPipelineFromGRPC(pipeline *grpc.Pipeline) ledger.Pipeline {
	_ = "STUB: not implemented"
	return *new(ledger.Pipeline)
}

func mapCursor[V any](ret *paginate.Cursor[V]) *grpc.Cursor { _ = "STUB: not implemented"; return nil }

func mapCursorFromGRPC[V any](ret *grpc.Cursor, data []V) *paginate.Cursor[V] {
	_ = "STUB: not implemented"
	return nil
}

func mapExporterFromGRPC(exporter *grpc.Exporter) ledger.Exporter {
	_ = "STUB: not implemented"
	return *new(ledger.Exporter)
}

func mapExporterConfigurationFromGRPC(from *grpc.ExporterConfiguration) ledger.ExporterConfiguration {
	_ = "STUB: not implemented"
	return *new(ledger.ExporterConfiguration)
}

func mapExporterConfiguration(configuration ledger.ExporterConfiguration) *grpc.ExporterConfiguration {
	_ = "STUB: not implemented"
	return nil
}
