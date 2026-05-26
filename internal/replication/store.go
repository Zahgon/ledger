package replication

import (
	"context"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/storage/common"
	"github.com/formancehq/ledger/internal/storage/driver"
	systemstore "github.com/formancehq/ledger/internal/storage/system"
)

//go:generate mockgen -write_source_comment=false -write_package_comment=false -source store.go -destination store_generated_test.go -package replication . LogFetcher

type LogFetcher interface {
	ListLogs(ctx context.Context, query common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Log], error)
}

type LogFetcherFn func(ctx context.Context, query common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Log], error)

func (fn LogFetcherFn) ListLogs(ctx context.Context, query common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Log], error) {
	_ = "STUB: not implemented"
	return nil,

		//go:generate mockgen -write_source_comment=false -write_package_comment=false -source store.go -destination store_generated_test.go -package replication . StorageDriver
		nil
}

type Storage interface {
	OpenLedger(context.Context, string) (LogFetcher, *ledger.Ledger, error)
	StorePipelineState(ctx context.Context, id string, lastLogID uint64) error

	ListExporters(ctx context.Context) (*paginate.Cursor[ledger.Exporter], error)
	CreateExporter(ctx context.Context, exporter ledger.Exporter) error
	DeleteExporter(ctx context.Context, id string) error
	GetExporter(ctx context.Context, id string) (*ledger.Exporter, error)
	UpdateExporter(ctx context.Context, exporter ledger.Exporter) error

	CreatePipeline(ctx context.Context, pipeline ledger.Pipeline) error
	DeletePipeline(ctx context.Context, id string) error
	UpdatePipeline(ctx context.Context, id string, o map[string]any) (*ledger.Pipeline, error)
	ListPipelines(ctx context.Context) (*paginate.Cursor[ledger.Pipeline], error)
	ListEnabledPipelines(ctx context.Context) ([]ledger.Pipeline, error)
	GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error)
}

type storageAdapter struct {
	*systemstore.DefaultStore
	storageDriver *driver.Driver
}

func (s *storageAdapter) UpdateExporter(ctx context.Context, exporter ledger.Exporter) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *storageAdapter) GetPipeline(ctx context.Context, id string) (*ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *storageAdapter) OpenLedger(ctx context.Context, name string) (LogFetcher, *ledger.Ledger, error) {
	_ = "STUB: not implemented"
	return *new(LogFetcher), nil, nil
}

func (s *storageAdapter) StorePipelineState(ctx context.Context, id string, lastLogID uint64) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *storageAdapter) ListEnabledPipelines(ctx context.Context) ([]ledger.Pipeline, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewStorageAdapter(storageDriver *driver.Driver, systemStore *systemstore.DefaultStore) Storage {
	_ = "STUB: not implemented"
	return *new(Storage)
}

var _ Storage = (*storageAdapter)(nil)
