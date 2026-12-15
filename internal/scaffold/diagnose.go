package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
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
		if target, linked := LinkedSkill(resolved); linked {
			if stale := StaleLinkedSkill(resolved); len(stale) > 0 {
				return doctor.New(component, doctor.Degraded, SkillDir+" links to "+target+", whose "+strings.Join(stale, ", ")+
					" differ from this Orai's", "update the skill where the link is managed (for mise skills, `mise skills upgrade` then `mise skills sync`); Orai writes nothing through the link")
			}
			return doctor.New(component, doctor.Healthy, "AGENTS.md block and role guide blocks match this version; "+SkillDir+
				" links to "+target+" (managed outside Orai, such as mise skills), which setup does not write", leaderHint(resolved))
		}
		return doctor.New(component, doctor.Healthy, "AGENTS.md block, skill and role guide blocks match this version", leaderHint(resolved))
	}
	sort.Strings(stale)
	return doctor.New(component, doctor.Degraded, "missing or not what this version generates: "+strings.Join(stale, ", "),
		"`orai setup` (rewrites only the generated files and blocks, with backups)")
}

// leaderHint is an optional step for a project whose role guides name the leader in
// their own text, as guides made before Orai 0.9 do, while orai.toml has no `leader`:
// with the key, setup keeps the leader in every guide's block.
func leaderHint(root string) string {
	data, err := os.ReadFile(filepath.Join(root, project.ConfigName))
	if err != nil {
		return ""
	}
	cfg, err := config.Parse(data)
	if err != nil || cfg.Leader != "" {
		return ""
	}
	for _, name := range cfg.RoleNames() {
		guide := cfg.Roles[name].Guide
		if guide == "" {
			continue
		}
		if text, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(guide))); err == nil && strings.Contains(string(text), "리더(`") {
			return "add `leader = \"<role or user>\"` to " + project.ConfigName + " so every role session is told who the leader is (" + guide + " names it in its own text)"
		}
	}
	return ""
}
