package ledger

import (
	"regexp"

	"github.com/uptrace/bun"

	"github.com/formancehq/go-libs/v5/pkg/types/metadata"
	"github.com/formancehq/go-libs/v5/pkg/types/time"

	"github.com/formancehq/ledger/pkg/features"
)

const (
	StateInitializing = "initializing"
	StateInUse        = "in-use"
)

type Ledger struct {
	bun.BaseModel `bun:"_system.ledgers,alias:ledgers"`

	Configuration
	ID        int        `json:"id" bun:"id,type:int,scanonly"`
	Name      string     `json:"name" bun:"name,type:varchar(255),pk"`
	AddedAt   time.Time  `json:"addedAt" bun:"added_at,type:timestamp,nullzero"`
	State     string     `json:"-" bun:"state,type:varchar(255),nullzero"`
	DeletedAt *time.Time `json:"deletedAt,omitempty" bun:"deleted_at,type:timestamp,nullzero"`
}

func (l Ledger) HasFeature(feature, value string) bool { _ = "STUB: not implemented"; return false }

func (l Ledger) WithMetadata(m metadata.Metadata) Ledger {
	_ = "STUB: not implemented"
	return *new(Ledger)
}

func New(name string, configuration Configuration) (*Ledger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewWithDefaults(name string) (*Ledger, error) { _ = "STUB: not implemented"; return nil, nil }

func MustNewWithDefault(name string) Ledger { _ = "STUB: not implemented"; return *new(Ledger) }

const (
	DefaultBucket = "_default"
)

var (
	ledgerNameFormat = regexp.MustCompile("^[0-9a-zA-Z_-]{1,63}$")
	bucketNameFormat = regexp.MustCompile("^[0-9a-zA-Z_-]{1,63}$")

	reservedLedgerName = []string{
		// Used for debug in urls...
		"_",
		"_info",
		"_healthcheck",
	}
)

type Configuration struct {
	Bucket   string              `json:"bucket" bun:"bucket,type:varchar(255)"`
	Metadata metadata.Metadata   `json:"metadata" bun:"metadata,type:jsonb,nullzero"`
	Features features.FeatureSet `json:"features" bun:"features,type:jsonb"`
}

func (c *Configuration) SetDefaults() { _ = "STUB: not implemented"; return }

func (c *Configuration) Validate() error { _ = "STUB: not implemented"; return nil }

func NewDefaultConfiguration() Configuration { _ = "STUB: not implemented"; return *new(Configuration) }
