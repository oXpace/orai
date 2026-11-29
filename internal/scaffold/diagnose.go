package scaffold

import (
	"errors"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/doctor"
)

// Diagnose reports whether the guidance setup generates (the AGENTS.md block, the skill,
// the block in each role guide) is what this Orai would write now. It plans as
// `orai setup` would and writes nothing.
func Diagnose(root string) doctor.Check {
	const component = "guidance"
	actions, _, err := Plan(root, Options{})
	var conflict *Conflict
	if errors.As(err, &conflict) {
		return doctor.New(component, doctor.Degraded, "setup would refuse to refresh the guidance: "+err.Error(), "fix the files named, then `orai setup`")
	}
	if err != nil {
		return doctor.New(component, doctor.Degraded, err.Error(), "`orai setup`")
	}
	resolved, _ := resolveRoot(root)
	skill := map[string]bool{}
	for _, file := range SkillFiles {
		skill[file.Rel] = true
	}
	ignores := map[string]bool{".gitignore": true, AgentsIgnore: true, LocalExclude: true}
	var stale []string
	for _, action := range actions {
		rel, err := filepath.Rel(resolved, action.Path)
		if err != nil || action.Data == nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		// The AGENTS.md block and role guide blocks; the ignore-file blocks are not guidance.
		if skill[rel] || (strings.Contains(action.Description, "Orai block") && !ignores[rel]) {
			stale = append(stale, rel)
		}
	}
	if len(stale) == 0 {
		return doctor.New(component, doctor.Healthy, "AGENTS.md block, skill and role guide blocks match this version", "")
	}
	sort.Strings(stale)
	return doctor.New(component, doctor.Degraded, "differs from what this version generates: "+strings.Join(stale, ", "),
		"`orai setup` (rewrites only the generated files and blocks, with backups)")
}
