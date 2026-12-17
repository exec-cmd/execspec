package spec

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileState describes whether the system spec is missing, still a stub, or filled in.
type FileState string

const (
	StateMissing FileState = "missing"
	StateStub    FileState = "stub"
	StateReady   FileState = "ready"
)

// SystemMode describes how the living system spec is stored under spec/.
type SystemMode string

const (
	SystemModeMissing  SystemMode = "missing"
	SystemModeFile     SystemMode = "file"
	SystemModeDir      SystemMode = "dir"
	SystemModeConflict SystemMode = "conflict"
)

// SystemInfo summarizes the state of SYSTEM.md or system/.
type SystemInfo struct {
	Mode      SystemMode
	State     FileState
	FileCount int
	HasIndex  bool
}

var htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)

// StatusReport summarizes the current state of spec/ and active config.
type StatusReport struct {
	Config          Config
	System          SystemInfo
	Ideas           []*Idea
	ArchivedIdeas   []*Idea
	IncludeArchived bool
}

// Status inspects spec/ and returns a compact summary report.
func Status(root string, includeArchived bool) (*StatusReport, error) {
	cfgInfo, err := LoadConfig(root)
	if err != nil {
		return nil, err
	}
	ideas, err := ScanIdeas(root)
	if err != nil {
		return nil, err
	}

	r := &StatusReport{
		Config:          cfgInfo.Effective,
		System:          inspectSystem(root),
		IncludeArchived: includeArchived,
	}

	for _, it := range ideas {
		if it.Archived {
			if includeArchived {
				r.ArchivedIdeas = append(r.ArchivedIdeas, it)
			}
		} else {
			r.Ideas = append(r.Ideas, it)
		}
	}
	return r, nil
}

func inspectSystem(root string) SystemInfo {
	filePath := filepath.Join(root, Dir, SystemFile)
	dirPath := filepath.Join(root, Dir, SystemDir)

	fileInfo, fileErr := os.Stat(filePath)
	hasFile := fileErr == nil && !fileInfo.IsDir()

	dirInfo, dirErr := os.Stat(dirPath)
	hasDir := dirErr == nil && dirInfo.IsDir()

	switch {
	case hasFile && hasDir:
		count, hasIndex, _ := inspectSystemDir(dirPath)
		return SystemInfo{
			Mode:      SystemModeConflict,
			State:     StateReady,
			FileCount: count,
			HasIndex:  hasIndex,
		}
	case hasFile:
		return SystemInfo{
			Mode:  SystemModeFile,
			State: inspectSystemFileState(filePath),
		}
	case hasDir:
		count, hasIndex, ready := inspectSystemDir(dirPath)
		state := StateStub
		if ready {
			state = StateReady
		}
		return SystemInfo{
			Mode:      SystemModeDir,
			State:     state,
			FileCount: count,
			HasIndex:  hasIndex,
		}
	default:
		return SystemInfo{
			Mode:  SystemModeMissing,
			State: StateMissing,
		}
	}
}

func inspectSystemFileState(path string) FileState {
	data, err := os.ReadFile(path)
	if err != nil {
		return StateMissing
	}
	content := string(data)
	if sectionHasContent(content, "Goal") ||
		sectionHasContent(content, "Overview") ||
		sectionHasContent(content, "How it works") {
		return StateReady
	}
	return StateStub
}

func inspectSystemDir(dirPath string) (fileCount int, hasIndex bool, ready bool) {
	_ = filepath.WalkDir(dirPath, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		fileCount++
		if p == filepath.Join(dirPath, SystemIndexFile) {
			hasIndex = true
		}
		if !ready {
			if data, readErr := os.ReadFile(p); readErr == nil && docHasBodyContent(string(data)) {
				ready = true
			}
		}
		return nil
	})
	return fileCount, hasIndex, ready
}

func docHasBodyContent(doc string) bool {
	cleaned := htmlCommentRe.ReplaceAllString(doc, "")
	for _, line := range strings.Split(cleaned, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		return true
	}
	return false
}

func sectionHasContent(doc, heading string) bool {
	cleaned := htmlCommentRe.ReplaceAllString(doc, "")
	lines := strings.Split(cleaned, "\n")
	target := "## " + heading
	inSection := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			if inSection {
				break
			}
			if trimmed == target {
				inSection = true
			}
			continue
		}
		if inSection && trimmed != "" {
			return true
		}
	}
	return false
}

// FormatStatus formats a StatusReport into a concise, agent-readable plain text block.
func FormatStatus(r *StatusReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s | Config: level=%s, lang=%s, spec_lang=%s\n",
		formatSystemSummary(r.System),
		r.Config.Level, r.Config.Lang, r.Config.SpecLang)

	b.WriteString("\nIdeas (open):\n")
	if len(r.Ideas) == 0 {
		b.WriteString("  none\n")
	} else {
		for _, it := range r.Ideas {
			tag := it.Kind + ", " + it.Status
			fmt.Fprintf(&b, "  [%-12s]  %-24s  %s\n", tag, it.Slug, it.Title)
		}
	}

	if r.IncludeArchived {
		b.WriteString("\nArchived ideas:\n")
		if len(r.ArchivedIdeas) == 0 {
			b.WriteString("  none\n")
		} else {
			for _, it := range r.ArchivedIdeas {
				tag := it.Kind + ", " + it.Status
				if it.Dropped {
					tag = it.Kind + ", dropped"
				}
				fmt.Fprintf(&b, "  [%-14s]  %-24s  %s\n", tag, it.Slug, it.Title)
			}
		}
	}

	return b.String()
}

func formatSystemSummary(s SystemInfo) string {
	switch s.Mode {
	case SystemModeFile:
		return fmt.Sprintf("SYSTEM.md: %s", s.State)
	case SystemModeDir:
		indexNote := ""
		if !s.HasIndex {
			indexNote = ", no INDEX.md"
		}
		return fmt.Sprintf("system/: %s (%d files%s)", s.State, s.FileCount, indexNote)
	case SystemModeConflict:
		return fmt.Sprintf("System: conflict (both SYSTEM.md and system/ with %d files)", s.FileCount)
	default:
		return "SYSTEM.md: missing"
	}
}
