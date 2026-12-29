package scaffold

import (
	"fmt"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/config"
)

// RoleSpec is one role `orai setup` should declare: `--role NAME=PROVIDER[:WORKTREE]`.
// An empty Worktree means the default: the project root for the project's first role,
// `.worktrees/<name>` for every later one.
type RoleSpec struct {
	Name, Provider, Worktree string
	Guide                    string // the example guide a preset writes; "" for none
}

// ParseRole reads a `--role` value. Names and providers are checked here so a typo is
// reported as a usage error before anything is planned.
func ParseRole(text string) (RoleSpec, error) {
	name, rest, ok := strings.Cut(text, "=")
	provider, worktree, _ := strings.Cut(rest, ":")
	spec := RoleSpec{Name: name, Provider: provider, Worktree: worktree}
	known := false
	for _, p := range config.Providers {
		known = known || p == provider
	}
	switch {
	case !ok || !known:
		return spec, fmt.Errorf("--role %q: expected NAME=PROVIDER[:WORKTREE] with provider %s",
			text, strings.Join(config.Providers, " or "))
	case !config.NamePattern.MatchString(name) || config.Reserved[name]:
		return spec, fmt.Errorf("--role %q: the name must match %s and not be a reserved word", text, config.NamePattern)
	}
	return spec, nil
}

// Preset is a named starting set of roles. Each role is a slot: the kind of work its
// guide template describes. Guides names the embedded template of a slot; a role
// without one gets the generic role.md. A template refers to the other slots as
// {{slot}}, never by a fixed name, so the roles can be named anything (ResolvePreset).
type Preset struct {
	Roles  []RoleSpec
	Guides map[string]string
	// Names maps each slot to the name its role was given.
	Names map[string]string
}

// Presets are shorthands for `--role` lists: `--preset manager-engineer` equals
// `--role manager=codex --role engineer=claude` with role guides written for that pair.
var Presets = map[string]Preset{
	"minimal": {},
	"manager-engineer": {
		Roles:  []RoleSpec{{Name: "manager", Provider: "codex"}, {Name: "engineer", Provider: "claude"}},
		Guides: map[string]string{"manager": "manager.md", "engineer": "engineer.md"},
		// The leader sets specs and makes the calls the two cannot: the user by default,
		// or a role given as `manager-engineer:leader=<role>`.
		Names: map[string]string{"leader": config.UserHandle},
	},
}

// presetAliases are names earlier versions used, kept working: each stands for a preset
// value of today.
var presetAliases = map[string]string{"pm-staff": "manager-engineer:manager=pm,engineer=staff"}

// ResolvePreset reads a `--preset` value: NAME, or NAME:SLOT=ROLE[,SLOT=ROLE...] to
// name the preset's roles (`manager-engineer:manager=pm,engineer=staff`). The guides
// keep their templates and refer to each other by the given names.
func ResolvePreset(text string) (Preset, error) {
	if text == "" {
		text = "minimal"
	}
	if current, ok := presetAliases[text]; ok {
		text = current
	}
	name, renames, renamed := strings.Cut(text, ":")
	base, ok := Presets[name]
	if !ok {
		return Preset{}, fmt.Errorf("unknown preset %q; choose from %s", name, strings.Join(PresetNames(), ", "))
	}
	preset := Preset{Guides: map[string]string{}, Names: map[string]string{}}
	for _, role := range base.Roles {
		preset.Names[role.Name] = role.Name
	}
	for slot, given := range base.Names {
		preset.Names[slot] = given // a slot that is not a session, such as the leader
	}
	if renamed {
		for _, pair := range strings.Split(renames, ",") {
			slot, role, ok := strings.Cut(pair, "=")
			if _, known := preset.Names[slot]; !ok || !known {
				slots := make([]string, 0, len(base.Roles)+len(base.Names))
				for _, r := range base.Roles {
					slots = append(slots, r.Name)
				}
				for slot := range base.Names {
					slots = append(slots, slot)
				}
				return Preset{}, fmt.Errorf("--preset %q: expected %s:SLOT=ROLE[,SLOT=ROLE] with SLOT one of: %s",
					text, name, strings.Join(slots, ", "))
			}
			// A slot that is not a session (the leader) may also be the user.
			_, other := base.Names[slot]
			if !(other && role == config.UserHandle) && (!config.NamePattern.MatchString(role) || config.Reserved[role]) {
				return Preset{}, fmt.Errorf("--preset %q: the role name %q must match %s and not be a reserved word", text, role, config.NamePattern)
			}
			preset.Names[slot] = role
		}
	}
	taken := map[string]bool{}
	for slot := range base.Names {
		taken[preset.Names[slot]] = true
	}
	for _, role := range base.Roles {
		given := preset.Names[role.Name]
		if taken[given] {
			return Preset{}, fmt.Errorf("--preset %q: two roles are named %q", text, given)
		}
		taken[given] = true
		if guide, ok := base.Guides[role.Name]; ok {
			preset.Guides[given] = guide
		}
		role.Name = given
		preset.Roles = append(preset.Roles, role)
	}
	return preset, nil
}

// PresetNames returns the known preset names in sorted order.
func PresetNames() []string {
	names := make([]string, 0, len(Presets))
	for name := range Presets {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

const rolesPlaceholder = "{{roles}}\n"

// noRoles is the roles section of a new orai.toml that declares none.
const noRoles = `# Roles: one resident agent session each, started with ` + "`orai <name>`" + `. Any name and count works.
# Add one with ` + "`orai setup --role NAME=PROVIDER`" + ` (for example --role lead=codex --role dev=claude),
# or by hand:
# [roles.lead]
# provider = "codex"        # codex | claude
# worktree = "."            # relative to this file; sibling worktrees like "../repo-lead" also work
# guide = ".agents/roles/lead.md"
# model = "..."             # optional; the provider's default otherwise
# effort = "..."            # optional
# branch = "trunk"          # optional; refuse to start on another branch
`

const rolesHeader = `# Roles: one resident agent session each, started with ` + "`orai <name>`" + `. Any name and count works.
# Add one with ` + "`orai setup --role NAME=PROVIDER`" + ` or by editing this file. Optional keys per role:
# model = "...", effort = "..." (the provider's defaults otherwise), branch = "trunk" (refuse another branch).
`

// guidePath is where setup writes a new role's guide.
func guidePath(name string) string { return ".agents/roles/" + name + ".md" }

// roleTable renders one [roles.<name>] table.
func roleTable(role RoleSpec) string {
	hint := ""
	if role.Worktree != "." {
		hint = "   # orai setup adds it as a git worktree on branch " + RoleBranch(role.Name)
	}
	text := fmt.Sprintf("[roles.%s]\nprovider = %q\nworktree = %q%s\n", role.Name, role.Provider, role.Worktree, hint)
	if role.Guide != "" {
		text += fmt.Sprintf("guide = %q\n", role.Guide)
	}
	return text
}

// newConfig is the orai.toml of a project that has none yet. leader, when set, is
// written as the top-level `leader` key.
func newConfig(roles []RoleSpec, leader string) string {
	section := noRoles
	if len(roles) > 0 {
		tables := make([]string, len(roles))
		for i, role := range roles {
			tables[i] = roleTable(role)
		}
		section = rolesHeader + strings.Join(tables, "\n")
	}
	section += "\n"
	if leader != "" {
		section = leaderLine(leader) + "\n" + section
	}
	return strings.Replace(Template("config.toml"), rolesPlaceholder, section, 1)
}

// leaderLine is the `leader` key of a new orai.toml.
func leaderLine(leader string) string {
	return fmt.Sprintf("leader = %q   # who sets specs and takes the decisions roles cannot: a role or \"user\". Role sessions are told\n", leader)
}

// roleGuide renders a preset's example guide for a role, written once when the role is
// added: the guide is the project's from then on, and Orai never writes to it again.
func roleGuide(preset Preset, role RoleSpec) string {
	pairs := []string{"{{name}}", role.Name, "{{worktree}}", role.Worktree}
	for slot, given := range preset.Names {
		pairs = append(pairs, "{{"+slot+"}}", given)
	}
	return strings.NewReplacer(pairs...).Replace(Template(preset.Guides[role.Name]))
}
