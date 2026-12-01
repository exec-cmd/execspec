package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/exec-cmd/execspec/src/skill"
)

func TestInstallSingleAgentGlobal(t *testing.T) {
	base := t.TempDir()

	dirs, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, false)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(base, ".gemini/config/skills/execspec")
	if len(dirs) != 1 || dirs[0] != want {
		t.Fatalf("got %v, want [%s]", dirs, want)
	}
	if _, err := os.Stat(filepath.Join(want, "SKILL.md")); err != nil {
		t.Fatalf("expected SKILL.md at %s: %v", want, err)
	}

	base2 := t.TempDir()
	dirs2, err := skill.Install(base2, skill.ScopeGlobal, []string{"claude"}, false)
	if err != nil {
		t.Fatal(err)
	}
	want2 := filepath.Join(base2, ".claude/skills/execspec")
	if len(dirs2) != 1 || dirs2[0] != want2 {
		t.Fatalf("got %v, want [%s]", dirs2, want2)
	}
}

func TestInstallAllProjectDeduplicates(t *testing.T) {
	base := t.TempDir()

	dirs, err := skill.Install(base, skill.ScopeProject, []string{"all"}, false)
	if err != nil {
		t.Fatal(err)
	}
	// claude -> .claude/skills/execspec, agents & antigravity -> .agents/skills/execspec
	if len(dirs) != 2 {
		t.Fatalf("expected 2 deduplicated directories, got %d: %v", len(dirs), dirs)
	}
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(d, "SKILL.md")); err != nil {
			t.Errorf("missing SKILL.md in %s: %v", d, err)
		}
	}
}

func TestInstallUnknownAgent(t *testing.T) {
	base := t.TempDir()
	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"unknown"}, false); err == nil {
		t.Fatal("expected error for unknown agent")
	}
}

func TestInstallForce(t *testing.T) {
	base := t.TempDir()

	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, false); err != nil {
		t.Fatal(err)
	}
	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, false); err == nil {
		t.Fatal("expected error when target already exists without --force")
	}
	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, true); err != nil {
		t.Fatalf("expected --force to overwrite existing target: %v", err)
	}
}
