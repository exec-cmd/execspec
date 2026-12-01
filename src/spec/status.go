package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileState describes whether a core spec file is missing, still a stub, or filled in.
type FileState string

const (
	StateMissing FileState = "missing"
	StateStub    FileState = "stub"
	StateReady   FileState = "ready"
)

var htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)

// StatusReport summarizes the current state of spec/.
type StatusReport struct {
	SpecState       FileState
	SystemState     FileState
	Updates         []*Update
	Ideas           []*Idea
	ArchivedUpdates []*Update
	ArchivedIdeas   []*Idea
	HistoryCount    int
	IncludeArchived bool
}

// Status inspects spec/ and returns a compact summary report.
func Status(root string, includeArchived bool) (*StatusReport, error) {
	updates, err := ScanUpdates(root)
	if err != nil {
		return nil, err
	}
	ideas, err := ScanIdeas(root)
	if err != nil {
		return nil, err
	}

	r := &StatusReport{
		SpecState:       inspectSpecState(filepath.Join(root, Dir, SpecFile)),
		SystemState:     inspectSystemState(filepath.Join(root, Dir, SystemFile)),
		HistoryCount:    countHistory(filepath.Join(root, Dir, HistoryFile)),
		IncludeArchived: includeArchived,
	}

	for _, u := range updates {
		if u.Archived {
			if includeArchived {
				r.ArchivedUpdates = append(r.ArchivedUpdates, u)
			}
		} else {
			r.Updates = append(r.Updates, u)
		}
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

func inspectSpecState(path string) FileState {
	data, err := os.ReadFile(path)
	if err != nil {
		return StateMissing
	}
	if sectionHasContent(string(data), "Goal") {
		return StateReady
	}
	return StateStub
}

func inspectSystemState(path string) FileState {
	data, err := os.ReadFile(path)
	if err != nil {
		return StateMissing
	}
	content := string(data)
	if sectionHasContent(content, "Overview") || sectionHasContent(content, "How it works") {
		return StateReady
	}
	return StateStub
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

func countHistory(path string) int {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	count := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			count++
		}
	}
	return count
}

// FormatStatus formats a StatusReport into a concise, agent-readable plain text block.
func FormatStatus(r *StatusReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "SPEC.md: %s | SYSTEM.md: %s | History: %d updates\n",
		r.SpecState, r.SystemState, r.HistoryCount)

	b.WriteString("\nUpdates (active):\n")
	if len(r.Updates) == 0 {
		b.WriteString("  none\n")
	} else {
		for _, u := range r.Updates {
			extra := ""
			if len(u.Ideas) > 0 {
				extra = fmt.Sprintf("  (ideas: %s)", strings.Join(u.Ideas, ", "))
			}
			fmt.Fprintf(&b, "  %s  %-24s  [%d/%d]%s  %s\n",
				u.ID(), u.Slug, u.Done, u.Total, extra, u.Title)
		}
	}

	b.WriteString("\nIdeas (open):\n")
	if len(r.Ideas) == 0 {
		b.WriteString("  none\n")
	} else {
		for _, it := range r.Ideas {
			fmt.Fprintf(&b, "  [%-5s]  %-24s  %s\n", it.Kind, it.Slug, it.Title)
		}
	}

	if r.IncludeArchived {
		b.WriteString("\nArchived updates:\n")
		if len(r.ArchivedUpdates) == 0 {
			b.WriteString("  none\n")
		} else {
			for _, u := range r.ArchivedUpdates {
				fmt.Fprintf(&b, "  %s  %-24s  %s\n", u.ID(), u.Slug, u.Title)
			}
		}

		b.WriteString("\nArchived ideas:\n")
		if len(r.ArchivedIdeas) == 0 {
			b.WriteString("  none\n")
		} else {
			for _, it := range r.ArchivedIdeas {
				tag := it.Kind
				if it.Dropped {
					tag += ", dropped"
				}
				fmt.Fprintf(&b, "  [%-14s]  %-24s  %s\n", tag, it.Slug, it.Title)
			}
		}
	}

	return b.String()
}
