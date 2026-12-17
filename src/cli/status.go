package cli

import (
	"fmt"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var statusAll bool

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show a compact summary of spec/",
	Long:  "Show the state of SYSTEM.md or system/, active config, and open ideas (with kind and raw/ready status).",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		report, err := spec.Status(root, statusAll)
		if err != nil {
			return err
		}
		fmt.Print(spec.FormatStatus(report))
		return nil
	},
}

func init() {
	statusCmd.Flags().BoolVar(&statusAll, "all", false, "include archived ideas")
	rootCmd.AddCommand(statusCmd)
}
