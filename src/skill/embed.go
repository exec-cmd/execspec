// Package skill embeds the execspec agent skills and installs them.
package skill

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

//go:embed skills
var files embed.FS

// Scope values supported by Install and TargetDir.
const (
	ScopeProject = "project"
	ScopeGlobal  = "global"
)

// SkillNames lists the bundled skills installed together in display order.
var SkillNames = []string{
	"execspec",
	"execspec-interview",
	"execspec-sync",
}

// Agent describes an AI coding agent and the root directory where it looks for skills.
type Agent struct {
	Name       string
	ProjectDir string
	GlobalDir  string
}

// Agents lists supported agents in display order.
var Agents = []Agent{
	{
		Name:       "claude",
		ProjectDir: ".claude/skills",
		GlobalDir:  ".claude/skills",
	},
	{
		Name:       "agents",
		ProjectDir: ".agents/skills",
		GlobalDir:  ".agents/skills",
	},
	{
		Name:       "antigravity",
		ProjectDir: ".agents/skills",
		GlobalDir:  ".gemini/config/skills",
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

// TargetDir returns the relative skills root path for agentName in scope ("project" or "global").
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

type installTarget struct {
	skillName string
	dir       string
}

// Install writes all embedded skills for the selected agents under base in scope.
// Passing an empty slice or "all" selects every supported agent.
// Resolved root paths are deduplicated, and without force it refuses before writing
// anything if any target skill directory already exists.
func Install(base, scope string, agents []string, force bool) ([]string, error) {
	selected := expandAgents(agents)
	var targets []installTarget
	seenRoots := map[string]bool{}
	for _, name := range selected {
		relRoot, err := TargetDir(name, scope)
		if err != nil {
			return nil, err
		}
		rootDir := filepath.Join(base, relRoot)
		if seenRoots[rootDir] {
			continue
		}
		seenRoots[rootDir] = true
		for _, sk := range SkillNames {
			dir := filepath.Join(rootDir, sk)
			if _, err := os.Stat(dir); err == nil && !force {
				return nil, fmt.Errorf("%s already exists; use --force to replace it", dir)
			}
			targets = append(targets, installTarget{skillName: sk, dir: dir})
		}
	}

	installed := make([]string, 0, len(targets))
	for _, t := range targets {
		sub, err := fs.Sub(files, path.Join("skills", t.skillName))
		if err != nil {
			return nil, err
		}
		if err := os.RemoveAll(t.dir); err != nil {
			return nil, err
		}
		if err := os.CopyFS(t.dir, sub); err != nil {
			return nil, err
		}
		installed = append(installed, t.dir)
	}
	return installed, nil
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
