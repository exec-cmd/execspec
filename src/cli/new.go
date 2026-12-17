package cli

import (
	"fmt"
	"strings"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var (
	ideaKind   string
	ideaStatus string
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new item in spec/",
}

var newIdeaCmd = &cobra.Command{
	Use:   "idea <title>",
	Short: "Create an idea file in spec/ideas/",
	Long:  "Create an unnumbered idea file in spec/ideas/<slug>.md with kind (idea, bug, drift) and status (raw, ready).",
	Example: "  xspec new idea \"Offline cache\"\n" +
		"  xspec new idea \"Crash on empty config\" --kind bug --status ready\n" +
		"  xspec new idea \"Auth timeout differs from spec\" --kind drift",
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		path, err := spec.NewIdea(root, strings.Join(args, " "), ideaKind, ideaStatus)
		if err != nil {
			return err
		}
		fmt.Println(rel(path))
		return nil
	},
}

func init() {
	newIdeaCmd.Flags().StringVar(&ideaKind, "kind", "idea", "idea kind: idea, bug, or drift")
	newIdeaCmd.Flags().StringVar(&ideaStatus, "status", "raw", "idea readiness: raw or ready")

	newCmd.AddCommand(newIdeaCmd)
	rootCmd.AddCommand(newCmd)
}
