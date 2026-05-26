package cmd

import (
	"github.com/spf13/cobra"

	"github.com/formancehq/ledger/internal/storage/driver"
)

func NewBucketUpgrade() *cobra.Command { _ = "STUB: not implemented"; return nil }

func withStorageDriver(cmd *cobra.Command, fn func(driver *driver.Driver) error) error {
	_ = "STUB: not implemented"
	return nil
}
