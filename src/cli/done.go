package cli

import (
	"fmt"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var doneOpt spec.DoneOptions

var doneCmd = &cobra.Command{
	Use:   "done <slug>",
	Short: "Close an idea and move it to spec/archive/",
	Long: "Close an active idea (by slug or file path) and move it to spec/archive/<slug>.md.\n" +
		"Use --drop to mark a retired or rejected idea with a dropped date.",
	Example: "  xspec done offline-cache\n" +
		"  xspec done old-experiment --drop",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		res, err := spec.Done(root, args[0], doneOpt)
		if err != nil {
			return err
		}
		label := "done"
		if res.Dropped {
			label = "dropped"
		}
		fmt.Printf("idea   %s %s -> %s\n", res.Slug, label, rel(res.ArchivePath))
		return nil
	},
}

func init() {
	doneCmd.Flags().BoolVar(&doneOpt.Drop, "drop", false, "mark the closed idea as dropped")

	rootCmd.AddCommand(doneCmd)
}
