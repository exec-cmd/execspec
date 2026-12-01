package spec_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/exec-cmd/execspec/src/spec"
)

func setup(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := spec.Init(root); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Login form":           "login-form",
		"  v0.6 — big update ": "v0-6-big-update",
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

	expectedDirs := []string{
		"spec/ideas",
		"spec/updates",
		"spec/archive/ideas",
		"spec/archive/updates",
	}
	for _, d := range expectedDirs {
		info, err := os.Stat(filepath.Join(root, d))
		if err != nil || !info.IsDir() {
			t.Errorf("expected directory %s: %v", d, err)
		}
	}

	for _, f := range []string{"spec/SPEC.md", "spec/SYSTEM.md", "spec/HISTORY.md"} {
		if _, err := os.Stat(filepath.Join(root, f)); err != nil {
			t.Errorf("expected file %s: %v", f, err)
		}
	}

	gi, err := os.ReadFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gi), "/spec/") {
		t.Errorf("expected /spec/ in .gitignore, got %q", string(gi))
	}

	// Idempotent on second run and preserves modified files.
	specPath := filepath.Join(root, "spec", "SPEC.md")
	if err := os.WriteFile(specPath, []byte("# Custom\n\n## Goal\nKeep me.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	created2, err := spec.Init(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(created2) != 0 {
		t.Errorf("expected second Init to create nothing, got %v", created2)
	}
	got, _ := os.ReadFile(specPath)
	if !strings.Contains(string(got), "Keep me.") {
		t.Errorf("expected second Init to preserve SPEC.md")
	}
}

func TestNewIdea(t *testing.T) {
	root := setup(t)

	p1, err := spec.NewIdea(root, "Offline cache", "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p1) != "offline-cache.md" {
		t.Errorf("got %s, want offline-cache.md", p1)
	}

	p2, err := spec.NewIdea(root, "Crash on empty config", "bug")
	if err != nil {
		t.Fatal(err)
	}
	p3, err := spec.NewIdea(root, "Timeout differs from spec", "drift")
	if err != nil {
		t.Fatal(err)
	}

	ideas, err := spec.ScanIdeas(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(ideas) != 3 {
		t.Fatalf("got %d ideas, want 3", len(ideas))
	}

	kinds := map[string]string{}
	for _, it := range ideas {
		kinds[it.Slug] = it.Kind
	}
	if kinds["offline-cache"] != "idea" || kinds["crash-on-empty-config"] != "bug" || kinds["timeout-differs-from-spec"] != "drift" {
		t.Errorf("unexpected idea kinds: %+v", kinds)
	}
	_ = p2
	_ = p3

	if _, err := spec.NewIdea(root, "Invalid kind test", "epic"); err == nil {
		t.Error("expected error for invalid kind")
	}

	// Duplicate active slug fails.
	if _, err := spec.NewIdea(root, "Offline cache", "idea"); err == nil {
		t.Error("expected error for duplicate active idea slug")
	}

	// Archive the idea and verify slug collision still fails against archive.
	if _, err := spec.Done(root, "offline-cache", spec.DoneOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Offline cache", "idea"); err == nil {
		t.Error("expected error for duplicate archived idea slug")
	}
}

func TestNewUpdate(t *testing.T) {
	root := setup(t)

	if _, err := spec.NewIdea(root, "Fast sync", "idea"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Archived idea", "idea"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Done(root, "archived-idea", spec.DoneOptions{}); err != nil {
		t.Fatal(err)
	}

	if _, err := spec.NewUpdate(root, "Bad link", []string{"missing-idea"}); err == nil {
		t.Error("expected error for missing linked idea")
	}
	if _, err := spec.NewUpdate(root, "Archived link", []string{"archived-idea"}); err == nil {
		t.Error("expected error for archived linked idea")
	}

	u1, err := spec.NewUpdate(root, "First update", []string{"fast-sync, fast-sync"})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(u1) != "001-first-update.md" {
		t.Errorf("got %s, want 001-first-update.md", u1)
	}

	// Close 001, then create 002; numbering must continue from archived updates.
	if _, err := spec.Done(root, "1", spec.DoneOptions{NoVerify: true}); err != nil {
		t.Fatal(err)
	}
	u2, err := spec.NewUpdate(root, "Second update", nil)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(u2) != "002-second-update.md" {
		t.Errorf("got %s, want 002-second-update.md", u2)
	}

	updates, err := spec.ScanUpdates(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(updates) != 2 {
		t.Fatalf("got %d updates, want 2", len(updates))
	}
	if len(updates[0].Ideas) != 1 || updates[0].Ideas[0] != "fast-sync" {
		t.Errorf("expected deduplicated linked idea fast-sync on 001, got %v", updates[0].Ideas)
	}
}

func TestDoneUpdate(t *testing.T) {
	root := setup(t)

	if _, err := spec.NewIdea(root, "Idea one", "idea"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Idea two", "bug"); err != nil {
		t.Fatal(err)
	}
	// Close idea-two beforehand to test graceful skip when update closes.
	if _, err := spec.Done(root, "idea-two", spec.DoneOptions{}); err != nil {
		t.Fatal(err)
	}

	uPath, err := spec.NewUpdate(root, "Release alpha", nil)
	if err != nil {
		t.Fatal(err)
	}
	content := `# 001 Release alpha

Ideas: idea-one, idea-two

## Goal
Ship alpha.

## Plan
- [ ] Unchecked task still allowed in weak CLI
- [x] Done task

Verify: go test ./...
Verify: go vet ./...
`
	if err := os.WriteFile(uPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	// Failing Verify blocks Done.
	_, err = spec.Done(root, "1", spec.DoneOptions{
		Run: func(cmd string) error {
			if strings.Contains(cmd, "vet") {
				return errors.New("vet failed")
			}
			return nil
		},
	})
	if err == nil {
		t.Fatal("expected Verify failure to block Done")
	}
	if _, statErr := os.Stat(uPath); statErr != nil {
		t.Fatal("update should remain active after Verify failure")
	}

	// --no-verify skips commands even if Run would fail.
	// First check normal passing Run archives update + open linked idea.
	var ran []string
	res, err := spec.Done(root, "001", spec.DoneOptions{
		Summary: "shipped alpha with idea one",
		Run: func(cmd string) error {
			ran = append(ran, cmd)
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 2 {
		t.Errorf("expected 2 Verify commands to run, ran %d (%v)", len(ran), ran)
	}
	if res.Kind != "update" || res.Ref != "001" {
		t.Errorf("unexpected DoneResult: %+v", res)
	}
	if len(res.ClosedIdeas) != 1 || res.ClosedIdeas[0] != "idea-one" {
		t.Errorf("expected only idea-one archived with update, got %v", res.ClosedIdeas)
	}
	if _, err := os.Stat(filepath.Join(root, "spec/archive/updates/001-release-alpha.md")); err != nil {
		t.Errorf("expected archived update: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "spec/archive/ideas/idea-one.md")); err != nil {
		t.Errorf("expected archived linked idea: %v", err)
	}

	// Create and close a second update with --no-verify; newest must appear first in HISTORY.md.
	u2Path, err := spec.NewUpdate(root, "Hotfix", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u2Path, []byte("# 002 Hotfix\n\nVerify: exit 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Done(root, "hotfix", spec.DoneOptions{
		NoVerify: true,
		Summary:  "urgent patch",
		Run: func(string) error {
			return errors.New("should not run")
		},
	}); err != nil {
		t.Fatal(err)
	}

	histData, err := os.ReadFile(filepath.Join(root, "spec/HISTORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	hist := string(histData)
	idx2 := strings.Index(hist, "002 Hotfix")
	idx1 := strings.Index(hist, "001 Release alpha")
	if idx2 == -1 || idx1 == -1 || idx2 >= idx1 {
		t.Errorf("expected newest update 002 before 001 in HISTORY.md:\n%s", hist)
	}
	if !strings.Contains(hist, "(ideas: idea-one)") || !strings.Contains(hist, "— shipped alpha with idea one") {
		t.Errorf("missing ideas or summary in HISTORY.md:\n%s", hist)
	}
}

func TestDoneIdeaAndAmbiguity(t *testing.T) {
	root := setup(t)

	if _, err := spec.NewIdea(root, "Drop me", "idea"); err != nil {
		t.Fatal(err)
	}
	res, err := spec.Done(root, "drop-me", spec.DoneOptions{Drop: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != "idea" || !res.Dropped {
		t.Errorf("unexpected DoneResult: %+v", res)
	}

	archived, err := os.ReadFile(res.ArchivePath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(archived), "dropped: ") {
		t.Errorf("expected dropped header in %s", string(archived))
	}

	// Closing an idea must not write to HISTORY.md.
	hist, err := os.ReadFile(filepath.Join(root, "spec/HISTORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(hist), "Drop me") {
		t.Errorf("HISTORY.md should only track updates, got:\n%s", string(hist))
	}

	// Ambiguity when update and idea share the same slug.
	if _, err := spec.NewIdea(root, "Sync cache", "drift"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewUpdate(root, "Sync cache", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Done(root, "sync-cache", spec.DoneOptions{NoVerify: true}); err == nil {
		t.Error("expected ambiguity error for shared slug")
	}
	if _, err := spec.Done(root, "idea:sync-cache", spec.DoneOptions{}); err != nil {
		t.Errorf("expected explicit idea: prefix to resolve ambiguity: %v", err)
	}
}

func TestStatus(t *testing.T) {
	root := setup(t)

	rep, err := spec.Status(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SpecState != spec.StateStub || rep.SystemState != spec.StateStub {
		t.Errorf("expected stub states on fresh init, got spec=%s system=%s", rep.SpecState, rep.SystemState)
	}

	if err := os.WriteFile(filepath.Join(root, "spec/SPEC.md"), []byte("# Demo\n\n## Goal\nBuild fast.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "spec/SYSTEM.md"), []byte("# System: Demo\n\n## Overview\nRuns locally.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := spec.NewIdea(root, "Better logs", "idea"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.NewIdea(root, "Old bug", "bug"); err != nil {
		t.Fatal(err)
	}
	if _, err := spec.Done(root, "old-bug", spec.DoneOptions{Drop: true}); err != nil {
		t.Fatal(err)
	}

	uPath, err := spec.NewUpdate(root, "Logging", []string{"better-logs"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(uPath, []byte("# 001 Logging\n\nIdeas: better-logs\n\n## Plan\n- [x] Step 1\n- [ ] Step 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	uDone, err := spec.NewUpdate(root, "Initial", nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = uDone
	if _, err := spec.Done(root, "2", spec.DoneOptions{NoVerify: true}); err != nil {
		t.Fatal(err)
	}

	rep2, err := spec.Status(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if rep2.SpecState != spec.StateReady || rep2.SystemState != spec.StateReady {
		t.Errorf("expected ready states, got spec=%s system=%s", rep2.SpecState, rep2.SystemState)
	}
	if rep2.HistoryCount != 1 {
		t.Errorf("expected HistoryCount 1, got %d", rep2.HistoryCount)
	}

	out := spec.FormatStatus(rep2)
	for _, want := range []string{
		"SPEC.md: ready | SYSTEM.md: ready | History: 1 updates",
		"001  logging",
		"[1/2]",
		"(ideas: better-logs)",
		"[idea ]  better-logs",
		"Archived updates:",
		"002  initial",
		"Archived ideas:",
		"[bug, dropped  ]  old-bug",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("FormatStatus missing %q in:\n%s", want, out)
		}
	}
}
