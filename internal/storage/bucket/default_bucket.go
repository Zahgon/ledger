package bucket

import (
	"context"
	_ "embed"

	"github.com/uptrace/bun"
	"go.opentelemetry.io/otel/trace"

	"github.com/formancehq/go-libs/v5/pkg/storage/migrations"

	ledger "github.com/formancehq/ledger/internal"
	"github.com/formancehq/ledger/pkg/features"
)

// stateless version (+1 regarding directory name, as migrations start from 1 in the lib)
const MinimalSchemaVersion = 50

type DefaultBucket struct {
	name string

	tracer trace.Tracer
}

func (b *DefaultBucket) IsInitialized(ctx context.Context, db bun.IDB) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (b *DefaultBucket) IsUpToDate(ctx context.Context, db bun.IDB) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (b *DefaultBucket) Migrate(ctx context.Context, db bun.IDB, options ...migrations.Option) error {
	_ = "STUB: not implemented"
	return nil
}

func (b *DefaultBucket) HasMinimalVersion(ctx context.Context, db bun.IDB) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (b *DefaultBucket) GetLastVersion(ctx context.Context, db bun.IDB) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (b *DefaultBucket) GetMigrationsInfo(ctx context.Context, db bun.IDB) ([]migrations.Info, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *DefaultBucket) AddLedger(ctx context.Context, db bun.IDB, l ledger.Ledger) error {
	_ = "STUB: not implemented"
	return nil
}

func NewDefault(tracer trace.Tracer, name string) *DefaultBucket {
	_ = "STUB: not implemented"
	return nil
}

type ledgerSetup struct {
	requireFeatures features.FeatureSet
	script          string
}

// notes: Be careful if changing the order of the migration.
// The actions on tables are organized following the same order used when committing a new transaction.
// It prevents deadlocks.
var ledgerSetups = []ledgerSetup{
	{
		script: `
		-- create a sequence for transactions by ledger instead of a sequence of the table as we want to have contiguous ids
		-- notes: we can still have "holes" on ids since a sql transaction can be reverted after a usage of the sequence
		create sequence "{{.Bucket}}"."transaction_id_{{.ID}}" owned by "{{.Bucket}}".transactions.id;
		select setval('"{{.Bucket}}"."transaction_id_{{.ID}}"', coalesce((
			select max(id) + 1
			from "{{.Bucket}}"."transactions"
			where ledger = '{{ .Name }}'
		), 1)::bigint, false);
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureTransactionMetadataHistory: "SYNC",
		},
		script: `
		create trigger "update_transaction_metadata_history_{{.ID}}"
		after update
		on "{{.Bucket}}"."transactions"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".update_transaction_metadata_history();
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureTransactionMetadataHistory: "SYNC",
		},
		script: `
		create trigger "insert_transaction_metadata_history_{{.ID}}"
		after insert
		on "{{.Bucket}}"."transactions"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".insert_transaction_metadata_history();
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureAccountMetadataHistory: "SYNC",
		},
		script: `
		create trigger "update_account_metadata_history_{{.ID}}"
		after update
		on "{{.Bucket}}"."accounts"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".update_account_metadata_history();
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureAccountMetadataHistory: "SYNC",
		},
		script: `
		create trigger "insert_account_metadata_history_{{.ID}}"
		after insert
		on "{{.Bucket}}"."accounts"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".insert_account_metadata_history();
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureMovesHistoryPostCommitEffectiveVolumes: "SYNC",
		},
		script: `
		create trigger "set_effective_volumes_{{.ID}}"
		before insert
		on "{{.Bucket}}"."moves"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".set_effective_volumes();
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureMovesHistoryPostCommitEffectiveVolumes: "SYNC",
		},
		script: `
		create trigger "update_effective_volumes_{{.ID}}"
		after insert
		on "{{.Bucket}}"."moves"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".update_effective_volumes();
		`,
	},
	{
		script: `
		-- create a sequence for logs by ledger instead of a sequence of the table as we want to have contiguous ids
		-- notes: we can still have "holes" on id since a sql transaction can be reverted after a usage of the sequence
		create sequence "{{.Bucket}}"."log_id_{{.ID}}" owned by "{{.Bucket}}".logs.id;
		select setval('"{{.Bucket}}"."log_id_{{.ID}}"', coalesce((
			select max(id) + 1
			from "{{.Bucket}}".logs
			where ledger = '{{ .Name }}'
		), 1)::bigint, false);
		`,
	},
	{
		requireFeatures: features.FeatureSet{
			features.FeatureHashLogs: "SYNC",
		},
		script: `
		create trigger "set_log_hash_{{.ID}}"
		before insert
		on "{{.Bucket}}"."logs"
		for each row
		when (
			new.ledger = '{{.Name}}'
		)
		execute procedure "{{.Bucket}}".set_log_hash();
		`,
	},
}
