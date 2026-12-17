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
	if len(dirs) != len(skill.SkillNames) {
		t.Fatalf("got %d dirs (%v), want %d", len(dirs), dirs, len(skill.SkillNames))
	}

	root := filepath.Join(base, ".gemini/config/skills")
	expectedFiles := []string{
		"execspec/SKILL.md",
		"execspec/references/ideas.md",
		"execspec-interview/SKILL.md",
		"execspec-interview/references/dev-engineering.md",
		"execspec-interview/references/dev-vibecoding.md",
		"execspec-interview/references/product-design.md",
		"execspec-interview/references/research-ops.md",
		"execspec-sync/SKILL.md",
		"execspec-sync/references/project-to-spec.md",
		"execspec-sync/references/spec-to-project.md",
	}
	for _, rel := range expectedFiles {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("expected installed file %s: %v", rel, err)
		}
	}

	base2 := t.TempDir()
	dirs2, err := skill.Install(base2, skill.ScopeGlobal, []string{"claude"}, false)
	if err != nil {
		t.Fatal(err)
	}
	wantFirst := filepath.Join(base2, ".claude/skills/execspec")
	if len(dirs2) != len(skill.SkillNames) || dirs2[0] != wantFirst {
		t.Fatalf("got %v, want %d dirs starting with %s", dirs2, len(skill.SkillNames), wantFirst)
	}
}

func TestInstallAllProjectDeduplicates(t *testing.T) {
	base := t.TempDir()

	dirs, err := skill.Install(base, skill.ScopeProject, []string{"all"}, false)
	if err != nil {
		t.Fatal(err)
	}
	// claude -> .claude/skills, agents & antigravity -> .agents/skills (2 roots * 3 skills = 6).
	wantCount := 2 * len(skill.SkillNames)
	if len(dirs) != wantCount {
		t.Fatalf("expected %d deduplicated directories, got %d: %v", wantCount, len(dirs), dirs)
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

func TestInstallForceAndAtomicRefusal(t *testing.T) {
	base := t.TempDir()

	// Pre-create one of the 3 skill dirs; without --force, Install must refuse before writing others.
	existing := filepath.Join(base, ".gemini/config/skills/execspec-sync")
	if err := os.MkdirAll(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, false); err == nil {
		t.Fatal("expected error when any target skill dir exists without --force")
	}
	if _, err := os.Stat(filepath.Join(base, ".gemini/config/skills/execspec")); !os.IsNotExist(err) {
		t.Fatal("expected atomic refusal without partial install")
	}

	if _, err := skill.Install(base, skill.ScopeGlobal, []string{"antigravity"}, true); err != nil {
		t.Fatalf("expected --force to overwrite existing target: %v", err)
	}
}
