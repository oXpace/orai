package runtime

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/providers"
)

// codexConfigFiles is what a Codex role needs in which project config file: the hook in
// the main checkout's .codex/config.toml (Codex reads a linked worktree's hooks there),
// the effort and MCP servers in the role's working folder's.
func codexConfigFiles(p *project.Project, role config.Role, cwd string) map[string]providers.CodexSettings {
	rootFile := filepath.Join(p.Root, ".codex", "config.toml")
	own := providers.CodexSettings{Effort: role.Effort, Servers: MCPServers(p, role)}
	files := map[string]providers.CodexSettings{rootFile: {Hook: hookCommand}}
	if ownFile := filepath.Join(cwd, ".codex", "config.toml"); sameDir(cwd, p.Root) {
		own.Hook = hookCommand
		files[rootFile] = own
	} else {
		files[ownFile] = own
	}
	return files
}

func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// CodexConfigPaths lists the files WriteCodexConfig writes for role.
func CodexConfigPaths(p *project.Project, role config.Role, cwd string) []string {
	var paths []string
	for path := range codexConfigFiles(p, role, cwd) {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}

// WriteCodexConfig puts the role's Codex settings into Orai's blocks of its project
// config files and keeps those files out of git (.git/info/exclude) unless git already
// ignores them. A file the repository tracks is not changed: that is an error. It
// returns notes on settings a file already sets itself.
func WriteCodexConfig(p *project.Project, role config.Role, cwd string) ([]string, error) {
	var notes []string
	for _, path := range CodexConfigPaths(p, role, cwd) {
		settings := codexConfigFiles(p, role, cwd)[path]
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return notes, err
		}
		merged, left, err := providers.MergeCodexConfig(string(data), settings)
		if err != nil {
			return notes, fmt.Errorf("%s: %w", path, err)
		}
		for _, note := range left {
			notes = append(notes, path+": "+note)
		}
		if merged == string(data) {
			continue
		}
		dir := filepath.Dir(filepath.Dir(path))
		if tracked(dir, ".codex/config.toml") {
			return notes, fmt.Errorf("%s is committed to the repository, so Orai does not write the role's Codex settings into it; "+
				"stop tracking it (git rm --cached .codex/config.toml and ignore it), then start the role again", path)
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return notes, err
		}
		mode := os.FileMode(0o644)
		if info, err := os.Stat(path); err == nil {
			mode = info.Mode().Perm()
		}
		if err := os.WriteFile(path, []byte(merged), mode); err != nil {
			return notes, err
		}
		if err := keepOutOfGit(dir, ".codex/config.toml"); err != nil {
			notes = append(notes, path+": could not add it to .git/info/exclude: "+err.Error())
		}
	}
	return notes, nil
}

// tracked reports whether git tracks rel in the checkout at dir (false outside git).
func tracked(dir, rel string) bool {
	return exec.Command("git", "-C", dir, "ls-files", "--error-unmatch", "--", rel).Run() == nil
}

// keepOutOfGit adds /rel to the repository's info/exclude unless git ignores it already.
func keepOutOfGit(dir, rel string) error {
	if err := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree").Run(); err != nil {
		return nil // not in git: nothing to keep it out of
	}
	if exec.Command("git", "-C", dir, "check-ignore", "-q", "--", rel).Run() == nil {
		return nil
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "--git-common-dir").Output()
	if err != nil {
		return err
	}
	common := strings.TrimSpace(string(out))
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	exclude := filepath.Join(common, "info", "exclude")
	existing, _ := os.ReadFile(exclude)
	line := "/" + rel
	for _, l := range strings.Split(string(existing), "\n") {
		if strings.TrimSpace(l) == line {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(exclude, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	prefix := ""
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		prefix = "\n"
	}
	_, err = f.WriteString(prefix + "# orai: Codex role settings (orai <role> writes them)\n" + line + "\n")
	return err
}
