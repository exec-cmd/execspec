package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/exec-cmd/execspec/src/skill"
	"github.com/exec-cmd/execspec/src/spec"
	"github.com/spf13/cobra"
)

var (
	installForce  bool
	installAgents []string
)

var installCmd = &cobra.Command{
	Use:   "install project|global",
	Short: "Install the execspec agent skills",
	Long: "Install the execspec agent skills (execspec, execspec-interview, execspec-sync)\n" +
		"for one or more coding agents under the project (git top-level) or your home directory (global).\n\n" +
		"Supported agents: claude, agents, antigravity, or all.\n" +
		"When --agent is omitted in an interactive terminal, prompts you to choose.",
	Example: "  xspec install global\n" +
		"  xspec install global --agent claude,antigravity\n" +
		"  xspec install project --agent all --force",
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	ValidArgs: []string{skill.ScopeProject, skill.ScopeGlobal},
	RunE: func(cmd *cobra.Command, args []string) error {
		scope := args[0]
		var base string
		var err error
		if scope == skill.ScopeGlobal {
			base, err = os.UserHomeDir()
		} else {
			base, err = os.Getwd()
			if err == nil {
				base = spec.ProjectRoot(base)
			}
		}
		if err != nil {
			return err
		}

		selected := installAgents
		if !cmd.Flags().Changed("agent") && isInteractiveStdin() {
			selected, err = promptAgents(base, scope)
			if err != nil {
				return err
			}
		}

		dirs, err := skill.Install(base, scope, selected, installForce)
		if err != nil {
			return err
		}
		for _, d := range dirs {
			fmt.Println("installed", rel(d))
		}
		return nil
	},
}

func isInteractiveStdin() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

func promptAgents(base, scope string) ([]string, error) {
	fmt.Println("Select agents to install the execspec skills:")
	for i, a := range skill.Agents {
		relDir, _ := skill.TargetDir(a.Name, scope)
		fmt.Printf("  %d) %-12s %s\n", i+1, a.Name, rel(filepath.Join(base, relDir)))
	}
	fmt.Println("  a) all [default]")
	fmt.Print("Choice (numbers or names, comma/space-separated): ")

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && len(line) == 0 {
		return nil, err
	}
	input := strings.TrimSpace(line)
	if input == "" || strings.EqualFold(input, "a") || strings.EqualFold(input, "all") {
		return []string{"all"}, nil
	}

	tokens := strings.Fields(strings.ReplaceAll(input, ",", " "))
	var chosen []string
	for _, tok := range tokens {
		if idx, convErr := strconv.Atoi(tok); convErr == nil {
			if idx < 1 || idx > len(skill.Agents) {
				return nil, fmt.Errorf("invalid choice %q (expected 1-%d or agent name)", tok, len(skill.Agents))
			}
			chosen = append(chosen, skill.Agents[idx-1].Name)
			continue
		}
		if _, err := skill.TargetDir(tok, scope); err != nil {
			return nil, err
		}
		chosen = append(chosen, tok)
	}
	return chosen, nil
}

func init() {
	installCmd.Flags().StringSliceVarP(&installAgents, "agent", "a", nil, "agents to install for: claude, agents, antigravity, or all")
	installCmd.Flags().BoolVar(&installForce, "force", false, "replace existing skill directories")

	rootCmd.AddCommand(installCmd)
}
