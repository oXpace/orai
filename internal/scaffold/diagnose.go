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
		return doctor.New(component, doctor.Degraded, "setup would refuse to refresh the guidance: "+strings.ReplaceAll(err.Error(), "\n", "; "), "fix the files named, then `orai setup`")
	}
	if err != nil {
		return doctor.New(component, doctor.Degraded, err.Error(), "`orai setup`")
	}
	resolved, _ := resolveRoot(root)
	var stale []string
	for _, action := range actions {
		if !action.Guidance {
			continue
		}
		if rel, err := filepath.Rel(resolved, action.Path); err == nil {
			stale = append(stale, filepath.ToSlash(rel))
		}
	}
	if len(stale) == 0 {
		return doctor.New(component, doctor.Healthy, "AGENTS.md block, skill and role guide blocks match this version", "")
	}
	sort.Strings(stale)
	return doctor.New(component, doctor.Degraded, "missing or not what this version generates: "+strings.Join(stale, ", "),
		"`orai setup` (rewrites only the generated files and blocks, with backups)")
}
