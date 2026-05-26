package ledger

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/queries"
	"github.com/formancehq/ledger/internal/storage/common"
)

type ControllerWithTraces struct {
	underlying Controller
	tracer     trace.Tracer

	beginTxHistogram                   metric.Int64Histogram
	commitHistogram                    metric.Int64Histogram
	rollbackHistogram                  metric.Int64Histogram
	listTransactionsHistogram          metric.Int64Histogram
	countTransactionsHistogram         metric.Int64Histogram
	getTransactionHistogram            metric.Int64Histogram
	countAccountsHistogram             metric.Int64Histogram
	listAccountsHistogram              metric.Int64Histogram
	getAccountHistogram                metric.Int64Histogram
	getAggregatedBalancesHistogram     metric.Int64Histogram
	listLogsHistogram                  metric.Int64Histogram
	importHistogram                    metric.Int64Histogram
	exportHistogram                    metric.Int64Histogram
	isDatabaseUpToDateHistogram        metric.Int64Histogram
	getVolumesWithBalancesHistogram    metric.Int64Histogram
	getStatsHistogram                  metric.Int64Histogram
	createTransactionHistogram         metric.Int64Histogram
	revertTransactionHistogram         metric.Int64Histogram
	saveTransactionMetadataHistogram   metric.Int64Histogram
	saveAccountMetadataHistogram       metric.Int64Histogram
	deleteTransactionMetadataHistogram metric.Int64Histogram
	deleteAccountMetadataHistogram     metric.Int64Histogram
	lockLedgerHistogram                metric.Int64Histogram
	insertSchemaHistogram              metric.Int64Histogram
	getSchemaHistogram                 metric.Int64Histogram
	listSchemasHistogram               metric.Int64Histogram
	runQueryHistogram                  metric.Int64Histogram
}

func (c *ControllerWithTraces) Info() ledger.Ledger {
	_ = "STUB: not implemented"
	return *new(ledger.Ledger)
}

func NewControllerWithTraces(underlying Controller, tracer trace.Tracer, meter metric.Meter) *ControllerWithTraces {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithTraces) BeginTX(ctx context.Context, options *sql.TxOptions) (Controller, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return *new(Controller), nil, nil
}

func (c *ControllerWithTraces) Commit(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithTraces) Rollback(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithTraces) GetMigrationsInfo(ctx context.Context) ([]migrations.Info, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) ListTransactions(ctx context.Context, q common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Transaction], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) CountTransactions(ctx context.Context, q common.ResourceQuery[any]) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *ControllerWithTraces) GetTransaction(ctx context.Context, query common.ResourceQuery[any]) (*ledger.Transaction, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) CountAccounts(ctx context.Context, a common.ResourceQuery[any]) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (c *ControllerWithTraces) ListAccounts(ctx context.Context, a common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Account], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) GetAccount(ctx context.Context, q common.ResourceQuery[any]) (*ledger.Account, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) GetAggregatedBalances(ctx context.Context, q common.ResourceQuery[ledger.GetAggregatedVolumesOptions]) (ledger.BalancesByAssets, error) {
	_ = "STUB: not implemented"
	return *new(ledger.BalancesByAssets), nil
}

func (c *ControllerWithTraces) ListLogs(ctx context.Context, q common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Log], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) Import(ctx context.Context, stream chan ledger.Log) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithTraces) Export(ctx context.Context, w ExportWriter) error {
	_ = "STUB: not implemented"
	return nil
}

func (c *ControllerWithTraces) IsDatabaseUpToDate(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (c *ControllerWithTraces) GetVolumesWithBalances(ctx context.Context, q common.PaginatedQuery[ledger.GetVolumesOptions]) (*paginate.Cursor[ledger.VolumesWithBalanceByAssetByAccount], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) CreateTransaction(ctx context.Context, parameters Parameters[CreateTransaction]) (*ledger.Log, *ledger.CreatedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithTraces) RevertTransaction(ctx context.Context, parameters Parameters[RevertTransaction]) (*ledger.Log, *ledger.RevertedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithTraces) SaveTransactionMetadata(ctx context.Context, parameters Parameters[SaveTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithTraces) SaveAccountMetadata(ctx context.Context, parameters Parameters[SaveAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithTraces) DeleteTransactionMetadata(ctx context.Context, parameters Parameters[DeleteTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithTraces) DeleteAccountMetadata(ctx context.Context, parameters Parameters[DeleteAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (c *ControllerWithTraces) InsertSchema(ctx context.Context, parameters Parameters[InsertSchema]) (*ledger.Log, *ledger.InsertedSchema, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (c *ControllerWithTraces) GetSchema(ctx context.Context, version string) (*ledger.Schema, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) ListSchemas(ctx context.Context, query common.PaginatedQuery[any]) (*paginate.Cursor[ledger.Schema], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (c *ControllerWithTraces) RunQuery(ctx context.Context, schemaVersion string, id string, query common.RunQuery, paginationConfig common.PaginationConfig) (*queries.ResourceKind, *paginate.Cursor[any], error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (c *ControllerWithTraces) GetStats(ctx context.Context) (Stats, error) {
	_ = "STUB: not implemented"
	return *new(Stats), nil
}

func (c *ControllerWithTraces) LockLedger(ctx context.Context) (Controller, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return *new(Controller), *new(bun.IDB), nil, nil
}

var _ Controller = (*ControllerWithTraces)(nil)
