package cli

import (
	"fmt"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var doneOpt spec.DoneOptions

var doneCmd = &cobra.Command{
	Use:   "done <ref>",
	Short: "Close an update or idea and move it to spec/archive/",
	Long: "Close an active update (by number or slug) or idea (by slug).\n" +
		"For an update: runs Verify commands, archives the update and any open linked ideas,\n" +
		"and prepends a line to spec/HISTORY.md.\n" +
		"For an idea: moves it to spec/archive/ideas/ (--drop marks it dropped).",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		if doneOpt.NoVerify {
			fmt.Println("skipping Verify commands (--no-verify)")
		}
		doneOpt.Run = func(c string) error {
			fmt.Println("verify:", c)
			return spec.Shell(root)(c)
		}
		res, err := spec.Done(root, args[0], doneOpt)
		if err != nil {
			return err
		}
		if res.Kind == "update" {
			fmt.Printf("update %s done -> %s\n", res.Ref, rel(res.ArchivePath))
			for _, slug := range res.ClosedIdeas {
				fmt.Printf("idea   %s archived\n", slug)
			}
			return nil
		}
		label := "done"
		if res.Dropped {
			label = "dropped"
		}
		fmt.Printf("idea   %s %s -> %s\n", res.Ref, label, rel(res.ArchivePath))
		return nil
	},
}

func init() {
	doneCmd.Flags().StringVar(&doneOpt.Summary, "summary", "", "short summary line for spec/HISTORY.md (updates only)")
	doneCmd.Flags().BoolVar(&doneOpt.NoVerify, "no-verify", false, "skip Verify commands")
	doneCmd.Flags().BoolVar(&doneOpt.Drop, "drop", false, "mark a closed idea as dropped")

	rootCmd.AddCommand(doneCmd)
}
