package clickhouse

import (
	"context"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"

	logging "github.com/formancehq/go-libs/v5/pkg/observe/log"

	"github.com/formancehq/ledger/internal/replication/config"
	"github.com/formancehq/ledger/internal/replication/drivers"
)

type Driver struct {
	db     driver.Conn
	config Config
	logger logging.Logger
}

func (c *Driver) Stop(_ context.Context) error { _ = "STUB: not implemented"; return nil }

func (c *Driver) Start(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Create the logs table
// One table is used for the entire stack

func (c *Driver) Accept(ctx context.Context, logs ...drivers.LogWithLedger) ([]error, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// if no timezone is specified, clickhouse assume the timezone is its local timezone
// since all our date are in UTC, we just need to pass +00:00 to clickhouse to inform it
// see https://clickhouse.com/docs/integrations/go#complex-types

func NewDriver(config Config, logger logging.Logger) (*Driver, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

var _ drivers.Driver = (*Driver)(nil)

type Config struct {
	DSN string `json:"dsn"`
}

func (cfg Config) Validate() error { _ = "STUB: not implemented"; return nil }

var _ config.Validator = (*Config)(nil)

const createLogsTable = `
	create table if not exists logs (
		ledger String,
		id              Int64,
		type            String,
		date            DateTime64(6, 'UTC'),
		data            JSON(
			transaction JSON(
				id UInt256,
				insertedAt DateTime64(6, 'UTC'),
				postings Array(JSON(
					source String,
					destination String,
					amount UInt256,
					asset String
				)),
				metadata Map(String, String),
				reference String,
				preCommitVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				postCommitVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				preCommitEffectiveVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				postCommitEffectiveVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				reverted Bool,
				timestamp DateTime64(6, 'UTC')
			),
			accountMetadata Map(String, Map(String, String)),
			targetId Variant(UInt256, String),
			targetType Nullable(String),
			metadata Map(String, String),
			key Nullable(String),
			revertedTransaction JSON(
				id UInt256,
				insertedAt DateTime64(6, 'UTC'),
				postings Array(JSON(
					source String,
					destination String,
					amount UInt256,
					asset String
				)),
				metadata Map(String, String),
				reference String,
				preCommitVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				postCommitVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				preCommitEffectiveVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				postCommitEffectiveVolumes Map(String, Map(String, JSON(input UInt256, output UInt256, balance Int256))),
				reverted Bool,
				timestamp DateTime64(6, 'UTC')
			)
		)
	)
	engine = ReplacingMergeTree
	partition by ledger
	primary key (ledger, id);
`

func OpenDB(logger logging.Logger, dsn string, debug bool) (driver.Conn, error) {
	_ = "STUB: not implemented"
	// Open database connection
	return *new(driver.Conn), nil
}
