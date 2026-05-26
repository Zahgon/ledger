package ledger

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/metric"
	noopmetrics "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	nooptracer "go.opentelemetry.io/otel/trace/noop"

	"github.com/formancehq/go-libs/v5/pkg/query"
	"github.com/formancehq/go-libs/v5/pkg/storage/bun/paginate"
	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/internal/queries"
	storagecommon "github.com/formancehq/ledger/internal/storage/common"
)

type DefaultController struct {
	store             Store
	parser            NumscriptParser
	machineParser     NumscriptParser
	interpreterParser NumscriptParser

	ledger ledger.Ledger

	tracer trace.Tracer
	meter  metric.Meter

	executeMachineHistogram metric.Int64Histogram
	deadLockCounter         metric.Int64Counter

	schemaEnforcementMode SchemaEnforcementMode

	createTransactionLp         *logProcessor[CreateTransaction, ledger.CreatedTransaction]
	revertTransactionLp         *logProcessor[RevertTransaction, ledger.RevertedTransaction]
	saveTransactionMetadataLp   *logProcessor[SaveTransactionMetadata, ledger.SavedMetadata]
	saveAccountMetadataLp       *logProcessor[SaveAccountMetadata, ledger.SavedMetadata]
	deleteTransactionMetadataLp *logProcessor[DeleteTransactionMetadata, ledger.DeletedMetadata]
	deleteAccountMetadataLp     *logProcessor[DeleteAccountMetadata, ledger.DeletedMetadata]
	insertSchemaLp              *logProcessor[InsertSchema, ledger.InsertedSchema]
}

func (ctrl *DefaultController) InsertSchema(ctx context.Context, parameters Parameters[InsertSchema]) (*ledger.Log, *ledger.InsertedSchema, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (ctrl *DefaultController) insertSchema(ctx context.Context, store Store, _schema *ledger.Schema, parameters Parameters[InsertSchema]) (*ledger.InsertedSchema, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) GetSchema(ctx context.Context, version string) (*ledger.Schema, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) ListSchemas(ctx context.Context, query storagecommon.PaginatedQuery[any]) (*paginate.Cursor[ledger.Schema], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) Info() ledger.Ledger {
	_ = "STUB: not implemented"
	return *new(ledger.Ledger)
}

func (ctrl *DefaultController) BeginTX(ctx context.Context, options *sql.TxOptions) (Controller, *bun.Tx, error) {
	_ = "STUB: not implemented"
	return *new(Controller), nil, nil
}

func (ctrl *DefaultController) Commit(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) Rollback(ctx context.Context) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) LockLedger(ctx context.Context) (Controller, bun.IDB, func() error, error) {
	_ = "STUB: not implemented"
	return *new(Controller), *new(bun.IDB), nil, nil
}

func NewDefaultController(
	l ledger.Ledger,
	store Store,
	numscriptParser NumscriptParser,
	machineParser NumscriptParser,
	interpreterParser NumscriptParser,
	opts ...DefaultControllerOption,
) *DefaultController {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) IsDatabaseUpToDate(ctx context.Context) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (ctrl *DefaultController) GetMigrationsInfo(ctx context.Context) ([]migrations.Info, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) ListTransactions(ctx context.Context, q storagecommon.PaginatedQuery[any]) (*paginate.Cursor[ledger.Transaction], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) CountTransactions(ctx context.Context, q storagecommon.ResourceQuery[any]) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (ctrl *DefaultController) GetTransaction(ctx context.Context, q storagecommon.ResourceQuery[any]) (*ledger.Transaction, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) CountAccounts(ctx context.Context, q storagecommon.ResourceQuery[any]) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (ctrl *DefaultController) ListAccounts(ctx context.Context, q storagecommon.PaginatedQuery[any]) (*paginate.Cursor[ledger.Account], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) GetAccount(ctx context.Context, q storagecommon.ResourceQuery[any]) (*ledger.Account, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) GetAggregatedBalances(ctx context.Context, q storagecommon.ResourceQuery[ledger.GetAggregatedVolumesOptions]) (ledger.BalancesByAssets, error) {
	_ = "STUB: not implemented"
	return *new(ledger.BalancesByAssets), nil
}

func (ctrl *DefaultController) ListLogs(ctx context.Context, q storagecommon.PaginatedQuery[any]) (*paginate.Cursor[ledger.Log], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) GetVolumesWithBalances(ctx context.Context, q storagecommon.PaginatedQuery[ledger.GetVolumesOptions]) (*paginate.Cursor[ledger.VolumesWithBalanceByAssetByAccount], error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) Import(ctx context.Context, stream chan ledger.Log) error {
	_ = "STUB: not implemented"
	return nil

	// We can import only if the ledger is empty.
}

func (ctrl *DefaultController) importLog(ctx context.Context, store Store, log ledger.Log) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) upsertTransactionAccounts(ctx context.Context, schema *ledger.Schema, tx *ledger.Transaction, accountMetadata ledger.AccountMetadata) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) Export(ctx context.Context, w ExportWriter) error {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) getParser(runtimeType ledger.RuntimeType) NumscriptParser {
	_ = "STUB: not implemented"
	return *new(NumscriptParser)
}

func (ctrl *DefaultController) createTransaction(ctx context.Context, store Store, schema *ledger.Schema, parameters Parameters[CreateTransaction]) (*ledger.CreatedTransaction, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) CreateTransaction(ctx context.Context, parameters Parameters[CreateTransaction]) (*ledger.Log, *ledger.CreatedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (ctrl *DefaultController) revertTransaction(ctx context.Context, store Store, _schema *ledger.Schema, parameters Parameters[RevertTransaction]) (*ledger.RevertedTransaction, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Check balances after the revert, all balances must be greater than 0

// if destination is also a source in some posting, since balances should only contain posting sources

// todo(waiting): break dependency on machine package
// notes(gfyrag): wait for the new interpreter

func (ctrl *DefaultController) RevertTransaction(ctx context.Context, parameters Parameters[RevertTransaction]) (*ledger.Log, *ledger.RevertedTransaction, bool, error) {
	_ = "STUB: not implemented"
	return nil, nil, false, nil
}

func (ctrl *DefaultController) saveTransactionMetadata(ctx context.Context, store Store, _schema *ledger.Schema, parameters Parameters[SaveTransactionMetadata]) (*ledger.SavedMetadata, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) SaveTransactionMetadata(ctx context.Context, parameters Parameters[SaveTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (ctrl *DefaultController) saveAccountMetadata(ctx context.Context, store Store, schema *ledger.Schema, parameters Parameters[SaveAccountMetadata]) (*ledger.SavedMetadata, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) SaveAccountMetadata(ctx context.Context, parameters Parameters[SaveAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (ctrl *DefaultController) deleteTransactionMetadata(ctx context.Context, store Store, _schema *ledger.Schema, parameters Parameters[DeleteTransactionMetadata]) (*ledger.DeletedMetadata, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) DeleteTransactionMetadata(ctx context.Context, parameters Parameters[DeleteTransactionMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (ctrl *DefaultController) deleteAccountMetadata(ctx context.Context, store Store, schema *ledger.Schema, parameters Parameters[DeleteAccountMetadata]) (*ledger.DeletedMetadata, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (ctrl *DefaultController) DeleteAccountMetadata(ctx context.Context, parameters Parameters[DeleteAccountMetadata]) (*ledger.Log, bool, error) {
	_ = "STUB: not implemented"
	return nil, false, nil
}

func (ctrl *DefaultController) runQueryFromCursor(ctx context.Context, template ledger.QueryTemplate, q storagecommon.RunQuery) (*queries.ResourceKind, *paginate.Cursor[any], error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func templateParamsToQuery[Opts any](params ledger.QueryTemplateParams[Opts], builder query.Builder, paginationConfig storagecommon.PaginationConfig) storagecommon.InitialPaginatedQuery[Opts] {
	_ = "STUB: not implemented"
	return nil
}

func (ctrl *DefaultController) RunQuery(ctx context.Context, schemaVersion string, id string, q storagecommon.RunQuery, paginationConfig storagecommon.PaginationConfig) (*queries.ResourceKind, *paginate.Cursor[any], error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

var _ Controller = (*DefaultController)(nil)

type DefaultControllerOption func(controller *DefaultController)

var defaultOptions = []DefaultControllerOption{
	WithMeter(noopmetrics.Meter{}),
	WithTracer(nooptracer.Tracer{}),
}

func WithMeter(meter metric.Meter) DefaultControllerOption {
	_ = "STUB: not implemented"
	return *new(DefaultControllerOption)
}

func WithTracer(tracer trace.Tracer) DefaultControllerOption {
	_ = "STUB: not implemented"
	return *new(DefaultControllerOption)
}

func WithSchemaEnforcementMode(mode SchemaEnforcementMode) DefaultControllerOption {
	_ = "STUB: not implemented"
	return *new(DefaultControllerOption)
}
