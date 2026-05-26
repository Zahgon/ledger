package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "provisioner",
	Short: "Provision a ledger instance",
	RunE:  run,
}

func Execute() { _ = "STUB: not implemented"; return }

func init() {
	rootCmd.Flags().String("config", "", "No default")
	rootCmd.Flags().String("state-store", "", "Where to store the state")
	rootCmd.Flags().String("ledger-url", "", "URL of the ledger")

	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func run(cmd *cobra.Command, _ []string) error { _ = "STUB: not implemented"; return nil }
