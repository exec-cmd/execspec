package cli

import (
	"os"
	"path/filepath"

	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

// version is set at build time: -ldflags "-X github.com/exec-cmd/execspec/src/cli.version=v0.7.0".
var version = "dev"

var rootCmd = &cobra.Command{
	Use:   "xspec",
	Short: "Spec-driven development in a private spec/ directory",
	Long: "xspec manages a private, git-ignored spec/ directory for AI-assisted\n" +
		"spec-driven development: living system spec (SYSTEM.md or system/),\n" +
		"raw/ready ideas, archive, user config, and embedded agent skills.",
	SilenceUsage: true,
	Version:      version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// specRoot finds the directory holding spec/, starting from cwd.
func specRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return spec.FindRoot(wd)
}

// rel shortens a path to be relative to cwd when that is shorter.
func rel(p string) string {
	wd, err := os.Getwd()
	if err != nil {
		return p
	}
	if r, err := filepath.Rel(wd, p); err == nil && len(r) < len(p) {
		return r
	}
	return p
}
