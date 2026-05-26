//go:build it

package env

import (
	. "github.com/formancehq/go-libs/v5/pkg/types/collections"

	"github.com/formancehq/ledger/pkg/features"
)

func BuildAllPossibleConfigurations() []Configuration { _ = "STUB: not implemented"; return nil }

type Configuration struct {
	Name       string
	FeatureSet features.FeatureSet
}

func (c Configuration) String() string { _ = "STUB: not implemented"; return "" }
