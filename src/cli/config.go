package cli

import (
	"fmt"
	"strings"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var configLocal bool

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Show or update execspec settings (level, lang, spec_lang)",
	Long: "Show effective execspec settings merged from the global config\n" +
		"(~/.config/execspec/config.yaml) and optional project override (spec/config.yaml).\n\n" +
		"Supported keys:\n" +
		"  level      beginner, intermediate (default), expert\n" +
		"  lang       chat response language, e.g. auto (default), ru, en\n" +
		"  spec_lang  language of files in spec/, e.g. en (default), ru",
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, _ := specRoot()
		info, err := spec.LoadConfig(root)
		if err != nil {
			return err
		}
		fmt.Printf("level:     %s\n", info.Effective.Level)
		fmt.Printf("lang:      %s\n", info.Effective.Lang)
		fmt.Printf("spec_lang: %s\n", info.Effective.SpecLang)
		fmt.Println()
		fmt.Printf("global: %s (%s)\n", info.GlobalPath, foundLabel(info.GlobalFound))
		if info.LocalPath != "" {
			fmt.Printf("local:  %s (%s)\n", rel(info.LocalPath), foundLabel(info.LocalFound))
		}
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value globally or for the current project",
	Example: "  xspec config set level expert\n" +
		"  xspec config set lang ru\n" +
		"  xspec config set spec_lang ru --local",
	Args: cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := resolveConfigTarget(configLocal)
		if err != nil {
			return err
		}
		if err := spec.SetConfigValue(path, args[0], args[1]); err != nil {
			return err
		}
		fmt.Printf("%s = %s (%s)\n", strings.ToLower(strings.TrimSpace(args[0])), strings.TrimSpace(args[1]), rel(path))
		return nil
	},
}

var configUnsetCmd = &cobra.Command{
	Use:   "unset <key>",
	Short: "Remove a configuration override globally or for the current project",
	Example: "  xspec config unset lang\n" +
		"  xspec config unset level --local",
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, err := resolveConfigTarget(configLocal)
		if err != nil {
			return err
		}
		removed, err := spec.UnsetConfigValue(path, args[0])
		if err != nil {
			return err
		}
		key := strings.ToLower(strings.TrimSpace(args[0]))
		if !removed {
			fmt.Printf("%s not set in %s\n", key, rel(path))
			return nil
		}
		fmt.Printf("unset %s (%s)\n", key, rel(path))
		return nil
	},
}

func resolveConfigTarget(local bool) (string, error) {
	if local {
		root, err := specRoot()
		if err != nil {
			return "", err
		}
		return spec.ProjectConfigPath(root), nil
	}
	return spec.GlobalConfigPath()
}

func foundLabel(found bool) string {
	if found {
		return "loaded"
	}
	return "not set"
}

func init() {
	configSetCmd.Flags().BoolVar(&configLocal, "local", false, "write to project spec/config.yaml instead of global config")
	configUnsetCmd.Flags().BoolVar(&configLocal, "local", false, "edit project spec/config.yaml instead of global config")

	configCmd.AddCommand(configSetCmd, configUnsetCmd)
	rootCmd.AddCommand(configCmd)
}
