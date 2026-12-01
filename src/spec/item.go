package spec

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	updateNameRe = regexp.MustCompile(`^(\d{3,})-(.+)\.md$`)
	boxRe        = regexp.MustCompile(`^\s*- \[([ xX])\] `)
)

// IdeaKinds lists the valid kinds for an idea item.
var IdeaKinds = []string{"idea", "bug", "drift"}

// Idea is a captured idea, bug, or spec drift under spec/ideas/.
type Idea struct {
	Slug     string
	Kind     string
	Title    string
	Path     string
	Archived bool
	Dropped  bool
}

// Update is a numbered work batch under spec/updates/.
type Update struct {
	Num      int
	Slug     string
	Title    string
	Path     string
	Archived bool
	Ideas    []string
	Done     int
	Total    int
	Verify   []string
}

// ID returns the zero-padded update number (at least 3 digits).
func (u *Update) ID() string {
	return fmt.Sprintf("%03d", u.Num)
}

func isValidKind(kind string) bool {
	for _, k := range IdeaKinds {
		if k == kind {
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
		{filepath.Join(root, Dir, Archive, IdeasDir), true},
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

// ScanUpdates reads all active and archived numbered updates, sorted by number.
func ScanUpdates(root string) ([]*Update, error) {
	var updates []*Update
	locations := []struct {
		dir      string
		archived bool
	}{
		{filepath.Join(root, Dir, UpdatesDir), false},
		{filepath.Join(root, Dir, Archive, UpdatesDir), true},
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
			if e.IsDir() {
				continue
			}
			m := updateNameRe.FindStringSubmatch(e.Name())
			if m == nil {
				continue
			}
			num, _ := strconv.Atoi(m[1])
			u := &Update{
				Num:      num,
				Slug:     m[2],
				Path:     filepath.Join(loc.dir, e.Name()),
				Archived: loc.archived,
			}
			if err := u.parse(); err != nil {
				return nil, err
			}
			updates = append(updates, u)
		}
	}
	sort.Slice(updates, func(i, j int) bool {
		if updates[i].Num != updates[j].Num {
			return updates[i].Num < updates[j].Num
		}
		return !updates[i].Archived && updates[j].Archived
	})
	return updates, nil
}

func (u *Update) parse() error {
	data, err := os.ReadFile(u.Path)
	if err != nil {
		return err
	}
	fenced := false
	seenIdeas := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if h, ok := strings.CutPrefix(line, "# "); ok && u.Title == "" {
			title := strings.TrimSpace(h)
			if rest, hasID := strings.CutPrefix(title, u.ID()); hasID {
				title = strings.TrimSpace(rest)
			}
			u.Title = title
		}
		if len(trimmed) >= 6 && strings.EqualFold(trimmed[:6], "ideas:") {
			for _, s := range splitIdeaRefs(trimmed[6:]) {
				if !seenIdeas[s] {
					seenIdeas[s] = true
					u.Ideas = append(u.Ideas, s)
				}
			}
		}
		if v, ok := strings.CutPrefix(trimmed, "Verify:"); ok {
			if cmd := strings.TrimSpace(v); cmd != "" {
				u.Verify = append(u.Verify, cmd)
			}
		}
		if m := boxRe.FindStringSubmatch(line); m != nil {
			u.Total++
			if m[1] != " " {
				u.Done++
			}
		}
	}
	if u.Title == "" {
		u.Title = u.Slug
	}
	return nil
}

func splitIdeaRefs(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || unicode.IsSpace(r)
	})
	var out []string
	for _, p := range parts {
		s := normalizeIdeaSlug(p)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func normalizeIdeaSlug(s string) string {
	s = strings.TrimSpace(s)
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
// It fails if kind is invalid or if an active or archived idea already uses the slug.
func NewIdea(root, title, kind string) (string, error) {
	if kind == "" {
		kind = "idea"
	}
	kind = strings.ToLower(strings.TrimSpace(kind))
	if !isValidKind(kind) {
		return "", fmt.Errorf("unknown kind %q, available: %s", kind, strings.Join(IdeaKinds, ", "))
	}
	slug := Slugify(title)
	if slug == "" {
		return "", errors.New("the title has no letters or digits")
	}

	activePath := filepath.Join(root, Dir, IdeasDir, slug+".md")
	archivePath := filepath.Join(root, Dir, Archive, IdeasDir, slug+".md")
	if _, err := os.Stat(activePath); err == nil {
		return "", fmt.Errorf("idea %q already exists at %s", slug, short(root, activePath))
	}
	if _, err := os.Stat(archivePath); err == nil {
		return "", fmt.Errorf("idea %q already exists in archive at %s", slug, short(root, archivePath))
	}

	body := strings.ReplaceAll(ideaTemplate, "{{kind}}", kind)
	body = strings.ReplaceAll(body, "{{title}}", strings.TrimSpace(title))
	if err := os.MkdirAll(filepath.Dir(activePath), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(activePath, []byte(body), 0o644); err != nil {
		return "", err
	}
	return activePath, nil
}

// NewUpdate creates a numbered update file under spec/updates/NNN-<slug>.md.
// Every slug in ideaSlugs must match an active idea under spec/ideas/.
func NewUpdate(root, title string, ideaSlugs []string) (string, error) {
	slug := Slugify(title)
	if slug == "" {
		return "", errors.New("the title has no letters or digits")
	}

	var normalized []string
	seen := map[string]bool{}
	for _, raw := range ideaSlugs {
		for _, s := range splitIdeaRefs(raw) {
			if seen[s] {
				continue
			}
			seen[s] = true
			activePath := filepath.Join(root, Dir, IdeasDir, s+".md")
			if _, err := os.Stat(activePath); err != nil {
				if os.IsNotExist(err) {
					archivePath := filepath.Join(root, Dir, Archive, IdeasDir, s+".md")
					if _, aErr := os.Stat(archivePath); aErr == nil {
						return "", fmt.Errorf("idea %q is already archived", s)
					}
					return "", fmt.Errorf("idea %q not found in %s", s, filepath.Join(Dir, IdeasDir))
				}
				return "", err
			}
			normalized = append(normalized, s)
		}
	}

	updates, err := ScanUpdates(root)
	if err != nil {
		return "", err
	}
	num := 1
	if len(updates) > 0 {
		num = updates[len(updates)-1].Num + 1
	}
	id := fmt.Sprintf("%03d", num)

	ideasBlock := ""
	if len(normalized) > 0 {
		ideasBlock = "\nIdeas: " + strings.Join(normalized, ", ") + "\n"
	}

	body := strings.ReplaceAll(updateTemplate, "{{num}}", id)
	body = strings.ReplaceAll(body, "{{title}}", strings.TrimSpace(title))
	body = strings.ReplaceAll(body, "{{ideas}}", ideasBlock)

	path := filepath.Join(root, Dir, UpdatesDir, id+"-"+slug+".md")
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("%s already exists", short(root, path))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// DoneOptions control how Done closes an update or idea.
type DoneOptions struct {
	Summary  string                 // optional one-line summary for HISTORY.md
	NoVerify bool                   // skip Verify commands on updates
	Drop     bool                   // mark idea as dropped when closing it
	Run      func(cmd string) error // runs one Verify command in root
}

// DoneResult describes what Done archived.
type DoneResult struct {
	Kind        string // "update" or "idea"
	Ref         string // update ID ("001") or idea slug
	Title       string
	ArchivePath string
	ClosedIdeas []string
	Dropped     bool
}

// Done closes an active update (running Verify, archiving linked ideas, and
// prepending to HISTORY.md) or an active idea (archiving it directly).
func Done(root, ref string, opt DoneOptions) (*DoneResult, error) {
	updates, err := ScanUpdates(root)
	if err != nil {
		return nil, err
	}
	ideas, err := ScanIdeas(root)
	if err != nil {
		return nil, err
	}

	kindHint := ""
	cleanRef := strings.TrimSpace(ref)
	if r, ok := strings.CutPrefix(cleanRef, "update:"); ok {
		kindHint = "update"
		cleanRef = strings.TrimSpace(r)
	} else if r, ok := strings.CutPrefix(cleanRef, "idea:"); ok {
		kindHint = "idea"
		cleanRef = strings.TrimSpace(r)
	}

	var matchedUpdate *Update
	var updateMatches []*Update
	if kindHint == "" || kindHint == "update" {
		num, numErr := strconv.Atoi(cleanRef)
		stemRef := strings.TrimSuffix(cleanRef, ".md")
		for _, u := range updates {
			if u.Archived {
				continue
			}
			stem := u.ID() + "-" + u.Slug
			if (numErr == nil && u.Num == num) || u.Slug == cleanRef || stem == stemRef {
				updateMatches = append(updateMatches, u)
			}
		}
		if len(updateMatches) > 1 {
			return nil, fmt.Errorf("%q matches %d updates; use the update number", ref, len(updateMatches))
		}
		if len(updateMatches) == 1 {
			matchedUpdate = updateMatches[0]
		}
	}

	var matchedIdea *Idea
	if kindHint == "" || kindHint == "idea" {
		ideaSlug := normalizeIdeaSlug(cleanRef)
		for _, it := range ideas {
			if it.Archived {
				continue
			}
			if it.Slug == ideaSlug {
				matchedIdea = it
				break
			}
		}
	}

	if matchedUpdate != nil && matchedIdea != nil {
		return nil, fmt.Errorf("%q matches both update %s and idea %s; use the update number or idea:%s", ref, matchedUpdate.ID(), matchedIdea.Slug, matchedIdea.Slug)
	}
	if matchedUpdate == nil && matchedIdea == nil {
		return nil, fmt.Errorf("no active update or idea matching %q", ref)
	}

	if matchedUpdate != nil {
		return closeUpdate(root, matchedUpdate, ideas, opt)
	}
	return closeIdea(root, matchedIdea, opt)
}

func closeUpdate(root string, u *Update, allIdeas []*Idea, opt DoneOptions) (*DoneResult, error) {
	if !opt.NoVerify && len(u.Verify) > 0 {
		if opt.Run == nil {
			opt.Run = Shell(root)
		}
		seen := map[string]bool{}
		for _, cmd := range u.Verify {
			if seen[cmd] {
				continue
			}
			seen[cmd] = true
			if err := opt.Run(cmd); err != nil {
				return nil, fmt.Errorf("cannot close %s: Verify `%s` failed: %w", u.ID(), cmd, err)
			}
		}
	}

	dst := filepath.Join(root, Dir, Archive, UpdatesDir, filepath.Base(u.Path))
	if err := moveToArchive(u.Path, dst); err != nil {
		return nil, err
	}

	activeBySlug := map[string]*Idea{}
	for _, it := range allIdeas {
		if !it.Archived {
			activeBySlug[it.Slug] = it
		}
	}

	var closedIdeas []string
	for _, slug := range u.Ideas {
		it, ok := activeBySlug[slug]
		if !ok {
			continue
		}
		ideaDst := filepath.Join(root, Dir, Archive, IdeasDir, filepath.Base(it.Path))
		if err := moveToArchive(it.Path, ideaDst); err != nil {
			return nil, err
		}
		closedIdeas = append(closedIdeas, slug)
		delete(activeBySlug, slug)
	}

	if err := prependHistory(root, u, closedIdeas, opt.Summary); err != nil {
		return nil, err
	}

	return &DoneResult{
		Kind:        "update",
		Ref:         u.ID(),
		Title:       u.Title,
		ArchivePath: dst,
		ClosedIdeas: closedIdeas,
	}, nil
}

func closeIdea(root string, it *Idea, opt DoneOptions) (*DoneResult, error) {
	if opt.Drop && !it.Dropped {
		data, err := os.ReadFile(it.Path)
		if err != nil {
			return nil, err
		}
		today := time.Now().Format("2006-01-02")
		updated := fmt.Sprintf("dropped: %s\n%s", today, string(data))
		if err := os.WriteFile(it.Path, []byte(updated), 0o644); err != nil {
			return nil, err
		}
	}

	dst := filepath.Join(root, Dir, Archive, IdeasDir, filepath.Base(it.Path))
	if err := moveToArchive(it.Path, dst); err != nil {
		return nil, err
	}

	return &DoneResult{
		Kind:        "idea",
		Ref:         it.Slug,
		Title:       it.Title,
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

func prependHistory(root string, u *Update, closedIdeas []string, summary string) error {
	p := filepath.Join(root, Dir, HistoryFile)
	today := time.Now().Format("2006-01-02")

	var b strings.Builder
	fmt.Fprintf(&b, "- %s · %s %s", today, u.ID(), u.Title)
	if out, err := exec.Command("git", "-C", root, "rev-parse", "--short", "HEAD").Output(); err == nil {
		if sha := strings.TrimSpace(string(out)); sha != "" {
			fmt.Fprintf(&b, " [%s]", sha)
		}
	}
	if len(closedIdeas) > 0 {
		fmt.Fprintf(&b, " (ideas: %s)", strings.Join(closedIdeas, ", "))
	}
	if s := strings.Join(strings.Fields(summary), " "); s != "" {
		fmt.Fprintf(&b, " — %s", s)
	}
	entry := b.String()

	data, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return os.WriteFile(p, []byte(historyStub+"\n"+entry+"\n"), 0o644)
	}
	if err != nil {
		return err
	}

	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	insertAt := len(lines)
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "- ") {
			insertAt = i
			break
		}
	}

	var out []string
	out = append(out, lines[:insertAt]...)
	if insertAt == len(lines) && len(out) > 0 && strings.TrimSpace(out[len(out)-1]) != "" {
		out = append(out, "")
	}
	out = append(out, entry)
	out = append(out, lines[insertAt:]...)
	return os.WriteFile(p, []byte(strings.Join(out, "\n")+"\n"), 0o644)
}

// Shell runs a Verify command in dir with the terminal attached.
func Shell(dir string) func(string) error {
	return func(command string) error {
		c := exec.Command("sh", "-c", command)
		if runtime.GOOS == "windows" {
			c = exec.Command("cmd", "/C", command)
		}
		c.Dir, c.Stdin, c.Stdout, c.Stderr = dir, os.Stdin, os.Stdout, os.Stderr
		return c.Run()
	}
}

// short is p relative to the project root, for messages.
func short(root, p string) string {
	if r, err := filepath.Rel(root, p); err == nil {
		return r
	}
	return p
}
