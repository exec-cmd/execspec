// Package skill embeds the execspec agent skill and installs it.
package skill

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

//go:embed SKILL.md references
var files embed.FS

// Scope values supported by Install and TargetDir.
const (
	ScopeProject = "project"
	ScopeGlobal  = "global"
)

// Agent describes an AI coding agent and where it looks for skills.
type Agent struct {
	Name       string
	ProjectDir string
	GlobalDir  string
}

// Agents lists supported agents in display order.
var Agents = []Agent{
	{
		Name:       "claude",
		ProjectDir: ".claude/skills/execspec",
		GlobalDir:  ".claude/skills/execspec",
	},
	{
		Name:       "agents",
		ProjectDir: ".agents/skills/execspec",
		GlobalDir:  ".agents/skills/execspec",
	},
	{
		Name:       "antigravity",
		ProjectDir: ".agents/skills/execspec",
		GlobalDir:  ".gemini/config/skills/execspec",
	},
}

// AgentNames returns the supported agent names in order.
func AgentNames() []string {
	names := make([]string, len(Agents))
	for i, a := range Agents {
		names[i] = a.Name
	}
	return names
}

func findAgent(name string) (Agent, bool) {
	key := strings.ToLower(strings.TrimSpace(name))
	for _, a := range Agents {
		if a.Name == key {
			return a, true
		}
	}
	return Agent{}, false
}

// TargetDir returns the relative skill path for agentName in scope ("project" or "global").
func TargetDir(agentName, scope string) (string, error) {
	a, ok := findAgent(agentName)
	if !ok {
		return "", fmt.Errorf("unknown agent %q, available: %s", agentName, strings.Join(AgentNames(), ", "))
	}
	switch scope {
	case ScopeProject:
		return a.ProjectDir, nil
	case ScopeGlobal:
		return a.GlobalDir, nil
	default:
		return "", fmt.Errorf("unknown scope %q, available: %s, %s", scope, ScopeProject, ScopeGlobal)
	}
}

// Install writes the embedded skill for the selected agents under base in scope.
// Passing an empty slice or "all" selects every supported agent.
// Resolved paths are deduplicated, and without force it refuses before writing
// anything if any target directory already exists.
func Install(base, scope string, agents []string, force bool) ([]string, error) {
	selected := expandAgents(agents)
	var dirs []string
	seen := map[string]bool{}
	for _, name := range selected {
		relDir, err := TargetDir(name, scope)
		if err != nil {
			return nil, err
		}
		dir := filepath.Join(base, relDir)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		if _, err := os.Stat(dir); err == nil && !force {
			return nil, fmt.Errorf("%s already exists; use --force to replace it", dir)
		}
		dirs = append(dirs, dir)
	}

	for _, dir := range dirs {
		if err := os.RemoveAll(dir); err != nil {
			return nil, err
		}
		if err := os.CopyFS(dir, files); err != nil {
			return nil, err
		}
	}
	return dirs, nil
}

func expandAgents(agents []string) []string {
	if len(agents) == 0 {
		return AgentNames()
	}
	for _, a := range agents {
		if strings.EqualFold(strings.TrimSpace(a), "all") {
			return AgentNames()
		}
	}
	return agents
}
