package cmd

import (
	"reflect"

	"github.com/spf13/cobra"

	"github.com/formancehq/ledger/internal/controller/ledger"
)

type commonConfig struct {
	NumscriptInterpreter        bool                         `mapstructure:"experimental-numscript-interpreter"`
	NumscriptInterpreterFlags   []string                     `mapstructure:"experimental-numscript-interpreter-flags"`
	ExperimentalFeaturesEnabled bool                         `mapstructure:"experimental-features"`
	ExperimentalExporters       bool                         `mapstructure:"experimental-exporters"`
	SemconvMetricsNames         bool                         `mapstructure:"semconv-metrics-names"`
	SchemaEnforcementMode       ledger.SchemaEnforcementMode `mapstructure:"schema-enforcement-mode"`
}

func decodeCronSchedule(sourceType, destType reflect.Type, value any) (any, error) {
	_ = "STUB: not implemented"
	return *new(any), nil
}

func LoadConfig[V any](cmd *cobra.Command) (*V, error) { _ = "STUB: not implemented"; return nil, nil }
