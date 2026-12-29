package scaffold

import (
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
)

// LocalExclude is the repository's uncommitted ignore file.
const LocalExclude = ".git/info/exclude"

// localIgnoreLines is what the settings in effect ignore beyond the shared ones.
func localIgnoreLines(shared, applied *config.Config) []string {
	if applied == nil || applied == shared {
		return nil
	}
	known := map[string]bool{}
	for _, line := range ignoreLines(shared) {
		known[line] = true
	}
	var extra []string
	for _, line := range ignoreLines(applied) {
		if !known[line] {
			extra = append(extra, line)
		}
	}
	// A role only this computer declares keeps its guide out of the repository; shared
	// roles' guides are committed like any project file.
	for _, name := range applied.RoleNames() {
		if _, isShared := shared.Roles[name]; isShared {
			continue
		}
		if rel := insideRel(applied.Roles[name].Guide); rel != "" {
			extra = append(extra, "/"+rel)
		}
	}
	return extra
}

// insideRel is a project-relative path cleaned to slashes, or "" when it is empty or
// leaves the project folder.
func insideRel(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return ""
	}
	clean := filepath.ToSlash(filepath.Clean(path))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return ""
	}
	return clean
}

// untrackedGuides lists the guides of shared roles that Git does not track yet, for a
// project inside a Git repository; nil when there are none or Git cannot tell.
func untrackedGuides(root string, shared *config.Config) []string {
	if shared == nil || project.WorktreeRoot(root) == "" {
		return nil
	}
	var guides []string
	for _, name := range shared.RoleNames() {
		if rel := insideRel(shared.Roles[name].Guide); rel != "" {
			guides = append(guides, rel)
		}
	}
	if len(guides) == 0 {
		return nil
	}
	cmd := exec.Command("git", append([]string{"ls-files", "--"}, guides...)...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	tracked := map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		tracked[line] = true
	}
	var missing []string
	for _, rel := range guides {
		if !tracked[rel] {
			missing = append(missing, rel)
		}
	}
	sort.Strings(missing)
	return missing
}

func parsedConfig(text string) *config.Config {
	cfg, err := config.Parse([]byte(text))
	if err != nil {
		return nil
	}
	return cfg
}

// ignoreLines returns the .gitignore block body: local state and indexes, plus the
// mailbox root and nested role worktrees for projects with roles.
//
// Role order comes from config.Config.RoleNames (sorted) rather than TOML declaration
// order, since the Go config parser (like Go maps in general) does not preserve source
// order; the result is deterministic.
func ignoreLines(cfg *config.Config) []string {
	lines := []string{"/" + project.StateName + "/", "/" + config.LocalName}
	add := func(v string) {
		for _, existing := range lines {
			if existing == v {
				return
			}
		}
		lines = append(lines, v)
	}
	if cfg != nil && cfg.Codegraph != nil {
		add("/.codegraph/")
	}
	if cfg != nil && len(cfg.Roles) > 0 {
		add("/" + project.MailName + "/")
		for _, name := range cfg.RoleNames() {
			role := cfg.Roles[name]
			if role.Worktree == "." {
				continue
			}
			var parts []string
			dotdot := false
			for _, part := range strings.Split(role.Worktree, "/") {
				if part == "" || part == "." {
					continue
				}
				if part == ".." {
					dotdot = true
					break
				}
				parts = append(parts, part)
			}
			add("/" + roleenv.Miserc)
			if dotdot || len(parts) == 0 {
				continue
			}
			add("/" + strings.Join(parts, "/") + "/")
		}
	}
	return lines
}
