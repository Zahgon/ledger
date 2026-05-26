package cmd

import (
	"github.com/spf13/cobra"
)

const (
	parallelFlag           = "parallel"
	ledgerFlag             = "ledger"
	ledgerMetadataFlag     = "ledger-metadata"
	ledgerBucketFlag       = "ledger-bucket"
	ledgerFeatureFlag      = "ledger-feature"
	untilLogIDFlag         = "until-log-id"
	clientIDFlag           = "client-id"
	clientSecretFlag       = "client-secret"
	authUrlFlag            = "auth-url"
	insecureSkipVerifyFlag = "insecure-skip-verify"
	httpClientTimeoutFlag  = "http-client-timeout"
	debugFlag              = "debug"
)

var (
	rootCmd = &cobra.Command{
		Use:          "generator <ledger-url> <script-location>",
		Short:        "Generate data for a ledger. WARNING: This is an experimental tool.",
		RunE:         run,
		Args:         cobra.ExactArgs(2),
		SilenceUsage: true,
	}
)

func init() {
	rootCmd.Flags().String(clientIDFlag, "", "Client ID")
	rootCmd.Flags().String(clientSecretFlag, "", "Client Secret")
	rootCmd.Flags().String(authUrlFlag, "", "Auth URL")
	rootCmd.Flags().Bool(insecureSkipVerifyFlag, false, "Skip TLS verification")
	rootCmd.Flags().IntP(parallelFlag, "p", 1, "Number of parallel users")
	rootCmd.Flags().StringP(ledgerFlag, "l", "default", "Ledger to feed")
	rootCmd.Flags().Int64P(untilLogIDFlag, "u", 0, "Stop after this transaction ID")
	rootCmd.Flags().String(ledgerBucketFlag, "", "Ledger bucket")
	rootCmd.Flags().StringSlice(ledgerMetadataFlag, []string{}, "Ledger metadata")
	rootCmd.Flags().StringSlice(ledgerFeatureFlag, []string{}, "Ledger features")
	rootCmd.Flags().Duration(httpClientTimeoutFlag, 0, "HTTP client timeout (default: no timeout)")
	rootCmd.Flags().Bool(debugFlag, false, "Enable debug logging")

	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

func Execute() { _ = "STUB: not implemented"; return }

func run(cmd *cobra.Command, args []string) error { _ = "STUB: not implemented"; return nil }

func extractSliceSliceFlag(cmd *cobra.Command, flagName string) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
