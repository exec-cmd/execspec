package spec

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unicode"
)

// IdeaKinds lists the valid kinds for an idea item.
var IdeaKinds = []string{"idea", "bug", "drift"}

// IdeaStatuses lists the valid readiness states for an idea item.
var IdeaStatuses = []string{"raw", "ready"}

// Idea is a captured idea, bug, or spec drift under spec/ideas/ (or archived in spec/archive/).
type Idea struct {
	Slug     string
	Kind     string
	Status   string
	Title    string
	Path     string
	Archived bool
	Dropped  bool
}

func isValidKind(kind string) bool {
	for _, k := range IdeaKinds {
		if k == kind {
			return true
		}
	}
	return false
}

func isValidStatus(status string) bool {
	for _, s := range IdeaStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// ScanIdeas reads all active and archived idea files, sorted by slug.
func ScanIdeas(root string) ([]*Idea, error) {
	var ideas []*Idea
	locations := []struct {
		dir      string
		archived bool
	}{
		{filepath.Join(root, Dir, IdeasDir), false},
		{filepath.Join(root, Dir, Archive), true},
	}
	for _, loc := range locations {
		entries, err := os.ReadDir(loc.dir)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			slug := strings.TrimSuffix(e.Name(), ".md")
			it := &Idea{
				Slug:     slug,
				Kind:     "idea",
				Status:   "raw",
				Path:     filepath.Join(loc.dir, e.Name()),
				Archived: loc.archived,
			}
			if err := it.parse(); err != nil {
				return nil, err
			}
			ideas = append(ideas, it)
		}
	}
	sort.Slice(ideas, func(i, j int) bool {
		if ideas[i].Slug != ideas[j].Slug {
			return ideas[i].Slug < ideas[j].Slug
		}
		return !ideas[i].Archived && ideas[j].Archived
	})
	return ideas, nil
}

func (it *Idea) parse() error {
	data, err := os.ReadFile(it.Path)
	if err != nil {
		return err
	}
	fenced := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "kind:") {
			k := strings.ToLower(strings.TrimSpace(trimmed[len("kind:"):]))
			if isValidKind(k) {
				it.Kind = k
			}
		} else if strings.HasPrefix(lower, "status:") {
			s := strings.ToLower(strings.TrimSpace(trimmed[len("status:"):]))
			if isValidStatus(s) {
				it.Status = s
			}
		} else if strings.HasPrefix(lower, "dropped:") {
			it.Dropped = true
		} else if h, ok := strings.CutPrefix(line, "# "); ok && it.Title == "" {
			it.Title = strings.TrimSpace(h)
		}
	}
	if it.Title == "" {
		it.Title = it.Slug
	}
	return nil
}

func normalizeIdeaSlug(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "idea:")
	s = strings.TrimSpace(s)
	s = filepath.ToSlash(s)
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimPrefix(s, "spec/ideas/")
	s = strings.TrimPrefix(s, "ideas/")
	s = strings.TrimSuffix(s, ".md")
	return strings.TrimSpace(s)
}

// Slugify converts a title into a lowercase hyphenated slug up to 50 runes.
func Slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(title) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			dash = false
		} else if !dash && b.Len() > 0 {
			b.WriteByte('-')
			dash = true
		}
	}
	s := strings.TrimSuffix(b.String(), "-")
	if r := []rune(s); len(r) > 50 {
		s = strings.TrimSuffix(string(r[:50]), "-")
	}
	return s
}

// NewIdea creates an unnumbered idea file under spec/ideas/<slug>.md.
// It fails if kind or status is invalid, or if an active or archived idea already uses the slug.
func NewIdea(root, title, kind, status string) (string, error) {
	if kind == "" {
		kind = "idea"
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if !isValidKind(kind) {
		return "", fmt.Errorf("unknown kind %q, available: %s", kind, strings.Join(IdeaKinds, ", "))
	}

	if status == "" {
		status = "raw"
	}
	status = strings.ToLower(strings.TrimSpace(status))
	if !isValidStatus(status) {
		return "", fmt.Errorf("unknown status %q, available: %s", status, strings.Join(IdeaStatuses, ", "))
	}

	slug := Slugify(title)
	if slug == "" {
		return "", errors.New("the title has no letters or digits")
	}

	activePath := filepath.Join(root, Dir, IdeasDir, slug+".md")
	archivePath := filepath.Join(root, Dir, Archive, slug+".md")
	if _, err := os.Stat(activePath); err == nil {
		return "", fmt.Errorf("idea %q already exists at %s", slug, short(root, activePath))
	}
	if _, err := os.Stat(archivePath); err == nil {
		return "", fmt.Errorf("idea %q already exists in archive at %s", slug, short(root, archivePath))
	}

	body := strings.ReplaceAll(ideaTemplate, "{{kind}}", kind)
	body = strings.ReplaceAll(body, "{{status}}", status)
	body = strings.ReplaceAll(body, "{{title}}", strings.TrimSpace(title))
	if err := os.MkdirAll(filepath.Dir(activePath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(activePath, []byte(body), 0o644); err != nil {
		return "", err
	}
	return activePath, nil
}

// DoneOptions control how Done closes an idea.
type DoneOptions struct {
	Drop bool // mark idea as dropped when closing it
}

// DoneResult describes the archived idea.
type DoneResult struct {
	Slug        string
	Title       string
	ArchivePath string
	Dropped     bool
}

// Done closes an active idea and moves it to spec/archive/<slug>.md.
func Done(root, ref string, opt DoneOptions) (*DoneResult, error) {
	ideas, err := ScanIdeas(root)
	if err != nil {
		return nil, err
	}

	ideaSlug := normalizeIdeaSlug(ref)
	var matched *Idea
	for _, it := range ideas {
		if !it.Archived && it.Slug == ideaSlug {
			matched = it
			break
		}
	}
	if matched == nil {
		return nil, fmt.Errorf("no active idea matching %q", ref)
	}

	if opt.Drop && !matched.Dropped {
		data, err := os.ReadFile(matched.Path)
		if err != nil {
			return nil, err
		}
		today := time.Now().Format("2006-01-02")
		updated := fmt.Sprintf("dropped: %s\n%s", today, string(data))
		if err := os.WriteFile(matched.Path, []byte(updated), 0o644); err != nil {
			return nil, err
		}
	}

	dst := filepath.Join(root, Dir, Archive, filepath.Base(matched.Path))
	if err := moveToArchive(matched.Path, dst); err != nil {
		return nil, err
	}

	return &DoneResult{
		Slug:        matched.Slug,
		Title:       matched.Title,
		ArchivePath: dst,
		Dropped:     opt.Drop,
	}, nil
}

func moveToArchive(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(dst); err == nil {
		return fmt.Errorf("%s already exists", dst)
	}
	return os.Rename(src, dst)
}

// short is p relative to the project root, for messages.
func short(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}
