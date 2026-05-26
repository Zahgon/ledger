package ledger

import (
	"database/sql/driver"
	"math/big"

	"github.com/invopop/jsonschema"
)

type Volumes struct {
	Input  *big.Int `json:"input"`
	Output *big.Int `json:"output"`
}

func (v Volumes) Value() (driver.Value, error) {
	_ = "STUB: not implemented"
	return *new(driver.Value), nil
}

func (v *Volumes) Scan(src interface{}) error {
	_ = "STUB: not implemented"
	// stored as (input, output)
	return nil
}

func (Volumes) JSONSchemaExtend(schema *jsonschema.Schema) { _ = "STUB: not implemented"; return }

func (v Volumes) Copy() Volumes { _ = "STUB: not implemented"; return *new(Volumes) }

func NewEmptyVolumes() Volumes { _ = "STUB: not implemented"; return *new(Volumes) }

func NewVolumesInt64(input, output int64) Volumes { _ = "STUB: not implemented"; return *new(Volumes) }

type VolumesWithBalanceByAssetByAccount struct {
	Account string `json:"account" bun:"account"`
	Asset   string `json:"asset" bun:"asset"`
	VolumesWithBalance
}

type VolumesWithBalance struct {
	Input   *big.Int `json:"input" bun:"input"`
	Output  *big.Int `json:"output" bun:"output"`
	Balance *big.Int `json:"balance" bun:"balance"`
}

type VolumesWithBalanceByAssets map[string]*VolumesWithBalance

func (v Volumes) MarshalJSON() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

func (v Volumes) Balance() *big.Int { _ = "STUB: not implemented"; return nil }

func (v Volumes) copy() Volumes { _ = "STUB: not implemented"; return *new(Volumes) }

type BalancesByAssets map[string]*big.Int

type VolumesByAssets map[string]Volumes

type BalancesByAssetsByAccounts map[string]BalancesByAssets

func (v VolumesByAssets) Balances() BalancesByAssets {
	_ = "STUB: not implemented"
	return *new(BalancesByAssets)
}

func (v VolumesByAssets) copy() VolumesByAssets {
	_ = "STUB: not implemented"
	return *new(VolumesByAssets)
}

type PostCommitVolumes map[string]VolumesByAssets

func (a PostCommitVolumes) SubtractPostings(postings Postings) PostCommitVolumes {
	_ = "STUB: not implemented"
	return *new(PostCommitVolumes)
}

func (a PostCommitVolumes) AddInput(account, asset string, input *big.Int) {
	_ = "STUB: not implemented"
	return
}

func (a PostCommitVolumes) AddOutput(account, asset string, output *big.Int) {
	_ = "STUB: not implemented"
	return
}

func (a PostCommitVolumes) Copy() PostCommitVolumes {
	_ = "STUB: not implemented"
	return *new(PostCommitVolumes)
}

func (a PostCommitVolumes) Merge(volumes PostCommitVolumes) PostCommitVolumes {
	_ = "STUB: not implemented"
	return *new(PostCommitVolumes)
}

type AggregatedVolumes struct {
	Aggregated VolumesByAssets `bun:"aggregated,type:jsonb"`
}

type Balances = map[string]map[string]*big.Int
