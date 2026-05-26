package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	cmd := &cobra.Command{
		Use: "tools",
	}
	schema := &cobra.Command{
		Use:  "schema",
		RunE: printSchema,
	}
	cmd.AddCommand(schema)

	if err := cmd.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func printSchema(_ *cobra.Command, _ []string) error { _ = "STUB: not implemented"; return nil }

//DoNotReference:             true,
