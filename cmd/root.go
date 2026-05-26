package cmd

import (
	"github.com/spf13/cobra"
)

const (
	ServiceName = "ledger"

	NumscriptInterpreterFlag        = "experimental-numscript-interpreter"
	NumscriptInterpreterFlagsToPass = "experimental-numscript-interpreter-flags"
	ExperimentalFeaturesFlag        = "experimental-features"
	ExperimentalExporters           = "experimental-exporters"
)

var (
	Version   = "develop"
	BuildDate = "-"
	Commit    = "-"
)

func NewRootCommand() *cobra.Command { _ = "STUB: not implemented"; return nil }

func newMigrationCommand() *cobra.Command { _ = "STUB: not implemented"; return nil }

func Execute() { _ = "STUB: not implemented"; return }
