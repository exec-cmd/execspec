package spec_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exec-cmd/execspec/src/spec"
)

func setup(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	if _, err := spec.Init(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Login form":           "login-form",
		"  v0.7 — big update ": "v0-7-big-update",
		"Форма входа":          "форма-входа",
		"!!!":                  "",
	}
	for in, want := range cases {
		if got := spec.Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInit(t *testing.T) {
	root := t.TempDir()
	created, err := spec.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(created) == 0 {
		t.Fatal("expected Init to report created paths")
	}

	for _, d := range []string{"spec/ideas", "spec/archive"} {
		info, err := os.Stat(filepath.Join(root, d))
		if err != nil || !info.IsDir() {
			t.Errorf("expected directory %s: %v", d, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "spec/SYSTEM.md")); err != nil {
		t.Errorf("expected spec/SYSTEM.md: %v", err)
	}
	for _, removed := range []string{"spec/SPEC.md", "spec/HISTORY.md", "spec/updates"} {
		if _, err := os.Stat(filepath.Join(root, removed)); !os.IsNotExist(err) {
			t.Errorf("expected %s not to be created", removed)
		}
	}

	gi, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gi), "/spec/") {
		t.Errorf("expected /spec/ in .gitignore, got %q", string(gi))
	}

	// Idempotent on second run and preserves modified SYSTEM.md.
	sysPath := filepath.Join(root, "spec", "SYSTEM.md")
	if err := os.WriteFile(sysPath, []byte("# System: Custom\n\n## Goal\nKeep me.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	created2, err := spec.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(created2) != 0 {
		t.Errorf("expected second Init to create nothing, got %v", created2)
	}
	got, _ := os.ReadFile(sysPath)
	if !strings.Contains(string(got), "Keep me.") {
		t.Errorf("expected second Init to preserve SYSTEM.md")
	}

	// When spec/system/ already exists, Init must not create a conflicting SYSTEM.md.
	rootDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(rootDir, "spec", "system"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Init(rootDir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(rootDir, "spec", "SYSTEM.md")); !os.IsNotExist(err) {
		t.Errorf("expected Init not to create SYSTEM.md when spec/system/ exists")
	}
}

func TestNewIdea(t *testing.T) {
	root := setup(t)

	p1, err := spec.NewIdea(root, "Offline cache", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) != "offline-cache.md" {
		t.Errorf("got %s, want offline-cache.md", p1)
	}
	body1, err := os.ReadFile(p1)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"kind: idea", "status: raw", "## Closing criteria"} {
		if !strings.Contains(string(body1), want) {
			t.Errorf("expected %q in idea template, got:\n%s", want, string(body1))
		}
	}

	if _, err := spec.NewIdea(root, "Crash on empty config", "bug", "ready"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Timeout differs from spec", "drift", "raw"); err != nil {
		t.Fatal(err)
	}

	ideas, err := spec.ScanIdeas(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 3 {
		t.Fatalf("got %d ideas, want 3", len(ideas))
	}

	bySlug := map[string]*spec.Idea{}
	for _, it := range ideas {
		bySlug[it.Slug] = it
	}
	if bySlug["offline-cache"].Kind != "idea" || bySlug["offline-cache"].Status != "raw" {
		t.Errorf("unexpected offline-cache metadata: %+v", bySlug["offline-cache"])
	}
	if bySlug["crash-on-empty-config"].Kind != "bug" || bySlug["crash-on-empty-config"].Status != "ready" {
		t.Errorf("unexpected crash-on-empty-config metadata: %+v", bySlug["crash-on-empty-config"])
	}
	if bySlug["timeout-differs-from-spec"].Kind != "drift" || bySlug["timeout-differs-from-spec"].Status != "raw" {
		t.Errorf("unexpected timeout-differs-from-spec metadata: %+v", bySlug["timeout-differs-from-spec"])
	}

	if _, err := spec.NewIdea(root, "Invalid kind test", "epic", "raw"); err == nil {
		t.Error("expected error for invalid kind")
	}
	if _, err := spec.NewIdea(root, "Invalid status test", "idea", "draft"); err == nil {
		t.Error("expected error for invalid status")
	}

	// Duplicate active slug fails.
	if _, err := spec.NewIdea(root, "Offline cache", "idea", "raw"); err == nil {
		t.Error("expected error for duplicate active idea slug")
	}

	// Archive the idea and verify slug collision still fails against flat spec/archive/.
	if _, err := spec.Done(root, "offline-cache", spec.DoneOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Offline cache", "idea", "raw"); err == nil {
		t.Error("expected error for duplicate archived idea slug")
	}
}

func TestDoneIdea(t *testing.T) {
	root := setup(t)

	if _, err := spec.NewIdea(root, "Drop me", "idea", "raw"); err != nil {
		t.Fatal(err)
	}
	res, err := spec.Done(root, "spec/ideas/drop-me.md", spec.DoneOptions{Drop: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Slug != "drop-me" || !res.Dropped {
		t.Errorf("unexpected DoneResult: %+v", res)
	}
	wantPath := filepath.Join(root, "spec", "archive", "drop-me.md")
	if res.ArchivePath != wantPath {
		t.Errorf("got ArchivePath %s, want %s", res.ArchivePath, wantPath)
	}

	archived, err := os.ReadFile(res.ArchivePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(archived), "dropped: ") {
		t.Errorf("expected dropped header in:\n%s", string(archived))
	}

	if _, err := spec.Done(root, "missing-idea", spec.DoneOptions{}); err == nil {
		t.Error("expected error for missing active idea")
	}
}

func TestConfig(t *testing.T) {
	root := setup(t)

	info, err := spec.LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if info.Effective.Level != "intermediate" || info.Effective.Lang != "auto" || info.Effective.SpecLang != "en" {
		t.Errorf("unexpected defaults: %+v", info.Effective)
	}
	if info.GlobalFound || info.LocalFound {
		t.Errorf("expected no config files loaded initially: %+v", info)
	}

	if err := spec.SetConfigValue(info.GlobalPath, "level", "expert"); err != nil {
		t.Fatal(err)
	}
	if err := spec.SetConfigValue(info.GlobalPath, "lang", "ru"); err != nil {
		t.Fatal(err)
	}

	// Project override takes precedence over global.
	localPath := spec.ProjectConfigPath(root)
	if err := spec.SetConfigValue(localPath, "level", "beginner"); err != nil {
		t.Fatal(err)
	}
	if err := spec.SetConfigValue(localPath, "spec_lang", "ru"); err != nil {
		t.Fatal(err)
	}

	info2, err := spec.LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if !info2.GlobalFound || !info2.LocalFound {
		t.Errorf("expected both global and local configs loaded: %+v", info2)
	}
	if info2.Effective.Level != "beginner" || info2.Effective.Lang != "ru" || info2.Effective.SpecLang != "ru" {
		t.Errorf("unexpected merged config: %+v", info2.Effective)
	}

	// Unset local level falls back to global.
	removed, err := spec.UnsetConfigValue(localPath, "level")
	if err != nil || !removed {
		t.Fatalf("expected unset level to remove key: removed=%v err=%v", removed, err)
	}
	removed2, err := spec.UnsetConfigValue(localPath, "spec_lang")
	if err != nil || !removed2 {
		t.Fatalf("expected unset spec_lang to remove key: removed=%v err=%v", removed2, err)
	}
	if _, err := os.Stat(localPath); !os.IsNotExist(err) {
		t.Errorf("expected empty config file to be removed")
	}

	info3, err := spec.LoadConfig(root)
	if err != nil {
		t.Fatal(err)
	}
	if info3.Effective.Level != "expert" || info3.Effective.SpecLang != "en" {
		t.Errorf("unexpected config after local unset: %+v", info3.Effective)
	}

	// Validation errors.
	if err := spec.SetConfigValue(info.GlobalPath, "unknown", "val"); err == nil {
		t.Error("expected error for unknown config key")
	}
	if err := spec.SetConfigValue(info.GlobalPath, "level", "guru"); err == nil {
		t.Error("expected error for invalid level")
	}
	if err := spec.SetConfigValue(info.GlobalPath, "lang", "en ru"); err == nil {
		t.Error("expected error for whitespace in config value")
	}
}

func TestStatusFileDirAndConflict(t *testing.T) {
	root := setup(t)

	rep, err := spec.Status(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.System.Mode != spec.SystemModeFile || rep.System.State != spec.StateStub {
		t.Errorf("expected SYSTEM.md stub on fresh init, got %+v", rep.System)
	}

	if err := os.WriteFile(filepath.Join(root, "spec/SYSTEM.md"), []byte("# System: Demo\n\n## Goal\nBuild fast.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Better logs", "idea", "raw"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Fix crash", "bug", "ready"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Old bug", "bug", "raw"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Done(root, "old-bug", spec.DoneOptions{Drop: true}); err != nil {
		t.Fatal(err)
	}

	rep2, err := spec.Status(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.System.Mode != spec.SystemModeFile || rep2.System.State != spec.StateReady {
		t.Errorf("expected SYSTEM.md ready, got %+v", rep2.System)
	}

	out := spec.FormatStatus(rep2)
	for _, want := range []string{
		"SYSTEM.md: ready | Config: level=intermediate, lang=auto, spec_lang=en",
		"[idea, raw   ]  better-logs",
		"[bug, ready  ]  fix-crash",
		"Archived ideas:",
		"[bug, dropped  ]  old-bug",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("FormatStatus missing %q in:\n%s", want, out)
		}
	}

	// Conflict when both SYSTEM.md and system/ exist.
	sysDir := filepath.Join(root, "spec", "system")
	if err := os.MkdirAll(sysDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sysDir, "INDEX.md"), []byte("# System Index\n\nOverview.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sysDir, "auth.md"), []byte("# Auth\n\nHandles sessions.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	repConflict, err := spec.Status(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if repConflict.System.Mode != spec.SystemModeConflict {
		t.Errorf("expected conflict mode, got %+v", repConflict.System)
	}
	if !strings.Contains(spec.FormatStatus(repConflict), "System: conflict") {
		t.Errorf("expected conflict warning in status output:\n%s", spec.FormatStatus(repConflict))
	}

	// Removing SYSTEM.md switches cleanly to system/ directory mode.
	if err := os.Remove(filepath.Join(root, "spec", "SYSTEM.md")); err != nil {
		t.Fatal(err)
	}
	repDir, err := spec.Status(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if repDir.System.Mode != spec.SystemModeDir || repDir.System.State != spec.StateReady || repDir.System.FileCount != 2 || !repDir.System.HasIndex {
		t.Errorf("expected ready system/ with 2 files and INDEX.md, got %+v", repDir.System)
	}
	if !strings.Contains(spec.FormatStatus(repDir), "system/: ready (2 files)") {
		t.Errorf("unexpected dir status output:\n%s", spec.FormatStatus(repDir))
	}
}
