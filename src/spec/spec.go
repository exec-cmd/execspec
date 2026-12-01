// Package spec reads and manages the spec/ directory: layout, constitution,
// system spec, ideas, updates, history, and archive. It knows nothing about the CLI.
package spec

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	Dir         = "spec"
	Archive     = "archive"
	IdeasDir    = "ideas"
	UpdatesDir  = "updates"
	SpecFile    = "SPEC.md"
	SystemFile  = "SYSTEM.md"
	HistoryFile = "HISTORY.md"
)

// folders created by Init under spec/.
var layoutFolders = []string{
	IdeasDir,
	UpdatesDir,
	filepath.Join(Archive, IdeasDir),
	filepath.Join(Archive, UpdatesDir),
}

// ProjectRoot is the git top-level of dir, or dir itself outside git.
func ProjectRoot(dir string) string {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return dir
	}
	return strings.TrimSpace(string(out))
}

// FindRoot walks up from dir to the nearest directory holding spec/.
func FindRoot(dir string) (string, error) {
	for d := dir; ; d = filepath.Dir(d) {
		if fi, err := os.Stat(filepath.Join(d, Dir)); err == nil && fi.IsDir() {
			return d, nil
		}
		if filepath.Dir(d) == d {
			return "", errors.New("no spec/ directory found; run `xspec init` first")
		}
	}
}

// Init creates the spec/ directory layout and stub files under root and ensures
// git ignores spec/. Existing files are preserved, so running it again is safe.
func Init(root string) ([]string, error) {
	var created []string
	for _, f := range layoutFolders {
		p := filepath.Join(root, Dir, f)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.MkdirAll(p, 0o755); err != nil {
			return created, err
		}
		created = append(created, p)
	}

	name := filepath.Base(root)
	stubs := []struct {
		rel  string
		body string
	}{
		{SpecFile, fmt.Sprintf(specStub, name)},
		{SystemFile, fmt.Sprintf(systemStub, name)},
		{HistoryFile, historyStub},
	}
	for _, s := range stubs {
		p := filepath.Join(root, Dir, s.rel)
		if _, err := os.Stat(p); err == nil {
			continue
		}
		if err := os.WriteFile(p, []byte(s.body), 0o644); err != nil {
			return created, err
		}
		created = append(created, p)
	}

	added, err := ensureIgnored(root)
	if err != nil {
		return created, err
	}
	if added {
		created = append(created, filepath.Join(root, ".gitignore")+" (+spec/)")
	}
	return created, nil
}

// ignored reports whether git ignores spec/; ok is false outside git.
func ignored(root string) (ignored, ok bool) {
	err := exec.Command("git", "-C", root, "check-ignore", "-q", Dir+"/").Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return true, true
	case errors.As(err, &exitErr) && exitErr.ExitCode() == 1:
		return false, true
	}
	return false, false
}

func ensureIgnored(root string) (bool, error) {
	if ign, _ := ignored(root); ign {
		return false, nil
	}
	path := filepath.Join(root, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case "spec", "spec/", "/spec", "/spec/":
			return false, nil
		}
	}
	if len(data) > 0 && !strings.HasSuffix(string(data), "\n") {
		data = append(data, '\n')
	}
	// Anchored, so nested folders such as src/spec stay tracked.
	data = append(data, "/"+Dir+"/\n"...)
	return true, os.WriteFile(path, data, 0o644)
}
