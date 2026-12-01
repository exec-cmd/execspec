package cli

import (
	"fmt"
	"strings"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var (
	ideaKind    string
	updateIdeas []string
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Create a new idea or update in spec/",
}

var newIdeaCmd = &cobra.Command{
	Use:   "idea <title>",
	Short: "Create an idea file in spec/ideas/",
	Long:  "Create an unnumbered idea file in spec/ideas/<slug>.md with kind idea, bug, or drift.",
	Example: "  xspec new idea \"Offline cache\"\n" +
		"  xspec new idea \"Crash on empty config\" --kind bug\n" +
		"  xspec new idea \"Auth timeout differs from spec\" --kind drift",
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		path, err := spec.NewIdea(root, strings.Join(args, " "), ideaKind)
		if err != nil {
			return err
		}
		fmt.Println(rel(path))
		return nil
	},
}

var newUpdateCmd = &cobra.Command{
	Use:   "update <title>",
	Short: "Create a numbered update file in spec/updates/",
	Long:  "Create a numbered update file in spec/updates/NNN-<slug>.md, optionally linked to open ideas.",
	Example: "  xspec new update \"Auth refresh\"\n" +
		"  xspec new update \"v0.6 release\" --ideas offline-cache,crash-on-empty-config",
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := specRoot()
		if err != nil {
			return err
		}
		path, err := spec.NewUpdate(root, strings.Join(args, " "), updateIdeas)
		if err != nil {
			return err
		}
		fmt.Println(rel(path))
		return nil
	},
}

func init() {
	newIdeaCmd.Flags().StringVar(&ideaKind, "kind", "idea", "idea kind: idea, bug, or drift")
	newUpdateCmd.Flags().StringSliceVar(&updateIdeas, "ideas", nil, "open idea slugs to link (comma-separated or repeated)")

	newCmd.AddCommand(newIdeaCmd, newUpdateCmd)
	rootCmd.AddCommand(newCmd)
}
