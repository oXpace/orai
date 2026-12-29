// Package scaffold plans every change `orai setup` would make, refuses to touch anything
// on any conflict, then applies the plan with backups (each write atomic).
//
// Existing AGENTS.md/.gitignore are never rewritten wholesale: only the marked Orai block
// changes. Files Orai generates carry a marker; files without it belong to the user.
//
// Orai does not depend on AMQ: it owns its own mailbox queue (internal/mail). There is
// no `.amqrc` and no `amq coop init` action; a project with roles instead gets a
// mailbox-initializing action that calls mail.Init directly.
package scaffold

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

//go:embed templates/*
var templatesFS embed.FS

// Generated marks files Orai owns outright (the skill's files): a file carrying it may
// be rewritten wholesale on template change; one without it belongs to the user.
const Generated = "<!-- orai:generated"

// generatedMark is what every generated file carries, in its own comment syntax.
const generatedMark = "orai:generated"

// DefaultBranch is the branch a new Git repository is initialized on.
const DefaultBranch = "trunk"

// InstallSpec is how a project pins Orai: a mise github-backend source until a release
// binary ships under a shorter identifier.
const InstallSpec = "github:oXpace/orai"

const (
	// SkillDir holds the Orai skill, which Orai regenerates.
	SkillDir = ".agents/skills/orai"
	// Skill is the skill's entry: messaging, and where the references are.
	Skill = SkillDir + "/SKILL.md"
	// AgentsIgnore is where versions before 0.10 kept the role guides untracked; setup
	// empties that block.
	AgentsIgnore = ".agents/.gitignore"
	// ClaudeSkillLink is the Claude Code skill symlink Orai maintains for Skill.
	ClaudeSkillLink = ".claude/skills/orai"
	// ClaudeSkillTarget is ClaudeSkillLink's relative link target.
	ClaudeSkillTarget = "../../.agents/skills/orai"
)

// SkillFiles are the skill's files and the template each is written from. The entry is
// read on every mail notification, so what is needed less often (finding documents and
// code, diagnosis and recovery) sits in references it points to.
var SkillFiles = []struct{ Rel, Template string }{
	{Skill, "skill.md"},
	{SkillDir + "/references/messages.md", "skill-messages.md"},
	{SkillDir + "/references/roles.md", "skill-roles.md"},
	{SkillDir + "/references/search.md", "skill-search.md"},
	{SkillDir + "/references/diagnosis.md", "skill-diagnosis.md"},
	{SkillDir + "/agents/openai.yaml", "skill-openai.yaml"},
}

// LinkedSkill reports the link target when SkillDir is a symbolic link: something else
// (mise `[skills]`, say) manages the skill there, often in a cache other projects share.
// setup then writes no skill file through it.
func LinkedSkill(root string) (string, bool) {
	p := filepath.Join(root, filepath.FromSlash(SkillDir))
	if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		return "", false
	}
	target, _ := os.Readlink(p)
	return target, true
}

// StaleLinkedSkill lists the skill files that, read through a linked SkillDir, are not
// what this Orai generates.
func StaleLinkedSkill(root string) []string {
	var stale []string
	for _, file := range SkillFiles {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(file.Rel)))
		if err != nil || string(data) != Template(file.Template) {
			stale = append(stale, file.Rel)
		}
	}
	return stale
}

// RetiredSkillFiles are skill files an older Orai generated and this one no longer
// does: the OpenSpec workflow copy and its notice (OpenSpec's own skills own those
// steps now). setup moves them into its backup when they still carry the mark.
var RetiredSkillFiles = []string{
	SkillDir + "/references/workflow.md",
	SkillDir + "/references/openspec-license.txt",
}

// OpenSpecConfig is OpenSpec's project configuration, which setup writes once with
// starter rules when the project declares OpenSpec.
const OpenSpecConfig = config.OpenSpecDir + "/config.yaml"

// miseFiles are the mise config files checked for an Orai pin, in lookup order.
var miseFiles = []string{"mise.toml", ".mise.toml", "mise.local.toml"}

// ownLifecycle reports a top-level `lifecycle:` key outside the Orai block: OpenSpec
// reads one only, so Orai must not add a second.
func ownLifecycle(text string) bool {
	var outside []string
	in := false
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, begin):
			in = true
		case strings.TrimRight(line, "\r") == Markers["hash"].End:
			in = false
		case !in:
			outside = append(outside, line)
		}
	}
	return regexp.MustCompile(`(?m)^lifecycle\s*:`).MatchString(strings.Join(outside, "\n"))
}

// topLevelKey matches a YAML line that starts a top-level setting.
var topLevelKey = regexp.MustCompile(`^([^\s#-][^:]*):(\s|$)`)

// FreeOpenSpecKeys moves the top-level settings that are not Orai's out of the Orai
// block, to just after it. OpenSpec adds a setting (skillsScope, githubCopilot) after
// the file's last one, which is the block's lifecycle, so it lands inside the block and
// rewriting or removing the block would drop it. Behind the block, the next setting
// OpenSpec adds lands outside.
func FreeOpenSpecKeys(text string) string {
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	lines := splitLinesKeepEnds(text)
	start, end := -1, -1
	for i, line := range lines {
		if start < 0 && strings.HasPrefix(line, begin) {
			start = i
		}
		if start >= 0 && strings.TrimRight(line, "\r\n") == Markers["hash"].End {
			end = i
			break
		}
	}
	if end < 0 {
		return text
	}
	// pending holds comments and blank lines until the line after them says whose they are.
	var ours, theirs, pending []string
	side := &ours
	for _, line := range lines[start+1 : end] {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			pending = append(pending, line)
			continue
		}
		if m := topLevelKey.FindStringSubmatch(line); m != nil {
			side = &theirs
			if strings.Trim(strings.TrimSpace(m[1]), `"'`) == "lifecycle" {
				side = &ours
			}
		}
		*side = append(append(*side, pending...), line)
		pending = nil
	}
	if len(theirs) == 0 {
		return text
	}
	*side = append(*side, pending...)
	return strings.Join(lines[:start+1], "") + strings.Join(ours, "") + lines[end] +
		"\n" + strings.Trim(strings.Join(theirs, ""), "\r\n") + "\n" + strings.Join(lines[end+1:], "")
}

// MiseFiles are the mise config files a project may have, in lookup order.
func MiseFiles() []string { return append([]string(nil), miseFiles...) }

// OraiPin reports the Orai version the project's mise files pin ("" with pinned false
// when none does), and whether root is Orai's own source checkout (never pinned).
func OraiPin(root string) (version string, pinned, source bool) {
	if isOraiSource(root) {
		return "", false, true
	}
	for _, name := range miseFiles {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		var doc map[string]any
		if toml.Unmarshal(data, &doc) != nil {
			continue
		}
		tools, _ := doc["tools"].(map[string]any)
		for key, value := range tools {
			if strings.HasPrefix(key, "github:") && strings.HasSuffix(strings.TrimRight(key, "/"), "/orai") {
				switch v := value.(type) {
				case string:
					return v, true, false
				case map[string]any:
					text, _ := v["version"].(string)
					return text, true, false
				}
				return "", true, false
			}
		}
	}
	return "", false, false
}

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

// Options selects what Plan sets up beyond the files every project gets.
type Options struct {
	Preset string     // a `--preset` value (ResolvePreset); "" means "minimal"
	Branch string     // "" means DefaultBranch; used only when a repository is created
	Roles  []RoleSpec // roles to declare, after the preset's
	Local  bool       // declare them in orai.local.toml (this computer only), not orai.toml
}

// localHeader opens an orai.local.toml that setup creates for a local role.
const localHeader = `# This computer's own Orai settings. Not committed.
# Applied over orai.toml key by key: a value here replaces the shared one, and a role
# or collection that is only here is added. More: ` + "`orai setup --help`" + `.
`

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

// WithoutBlock is withoutBlock for other packages (`orai setup --uninstall`).
func WithoutBlock(text, style string) (string, bool) { return withoutBlock(text, style) }

// withoutBlock is text with its Orai block (and the blank lines just before it) taken
// out; found is false when text has none.
func withoutBlock(text, style string) (string, bool) {
	m := Markers[style]
	prefix := strings.SplitN(m.Begin, " (", 2)[0]
	lines := splitLinesKeepEnds(text)
	start, end := -1, -1
	for i, line := range lines {
		if start < 0 && strings.HasPrefix(line, prefix) {
			start = i
		}
		if start >= 0 && strings.TrimRight(line, "\r\n") == m.End {
			end = i
			break
		}
	}
	if start < 0 || end < 0 {
		return text, false
	}
	head := strings.TrimRight(strings.Join(lines[:start], ""), " \t\r\n")
	tail := strings.Join(lines[end+1:], "")
	if head == "" {
		return strings.TrimLeft(tail, "\r\n"), true
	}
	if strings.TrimSpace(tail) == "" {
		return head + "\n", true
	}
	return head + "\n\n" + strings.TrimLeft(tail, "\r\n"), true
}

// marker is one style's begin/end pair.
type marker struct{ Begin, End string }

// Markers are the managed-block delimiters, keyed by style: "md" (AGENTS.md, HTML
// comments) and "hash" (.gitignore, shell comments).
var Markers = map[string]marker{
	"md":   {"<!-- orai:begin (managed by `orai setup`; edit outside this block) -->", "<!-- orai:end -->"},
	"hash": {"# orai:begin (managed by `orai setup`)", "# orai:end"},
}

// Conflict lists every problem Plan found; Apply is never reached while any remain.
type Conflict struct{ messages []string }

func (c *Conflict) Error() string { return strings.Join(c.messages, "\n") }

// Template returns the embedded template's text. Templates are a fixed, build-time
// resource: a missing name is a programmer error, not a runtime condition to recover
// from, so this panics instead of returning an error.
func Template(name string) string {
	data, err := templatesFS.ReadFile("templates/" + name)
	if err != nil {
		panic(fmt.Sprintf("scaffold: missing embedded template %q: %v", name, err))
	}
	return string(data)
}

// Action is one planned filesystem change.
type Action struct {
	Description string
	Path        string
	Data        []byte
	Mode        os.FileMode // ignored when the file already exists: its current mode wins
	Backup      bool
	Symlink     string       // relative link target; mutually exclusive with Data/Run
	Run         func() error // delegated action (git init, mailbox init); mutually exclusive with Data/Symlink
	Guidance    bool         // the skill, the AGENTS.md block or a role guide: what `orai doctor` calls guidance
	Remove      bool         // move Path into the backup run instead of writing it
	// Worktree, when set, is the branch of a git worktree to add at Path with
	// WorktreeArgs (`git worktree add ...` run in the project folder).
	Worktree     string
	WorktreeArgs []string
}

// ManagedBlock returns the file text with the Orai block inserted or replaced, and
// whether the result is well-formed. existing is nil for a file that does not exist yet.
// The begin marker is matched by prefix, so a block written with older wording (for
// example the legacy "managed by `orai init`" phrasing) is replaced rather than
// duplicated.
func ManagedBlock(existing *string, body, style string) (string, bool) {
	m := Markers[style]
	prefix := strings.SplitN(m.Begin, " (", 2)[0]
	block := m.Begin + "\n" + strings.TrimRight(body, " \t\r\n") + "\n" + m.End + "\n"
	if existing == nil {
		return block, true
	}
	text := *existing
	lines := splitLinesKeepEnds(text)
	var starts, ends []int
	for i, line := range lines {
		if strings.HasPrefix(line, prefix) {
			starts = append(starts, i)
		}
		if strings.TrimRight(line, "\n") == m.End {
			ends = append(ends, i)
		}
	}
	if len(starts) != len(ends) || len(starts) > 1 || (len(starts) > 0 && ends[0] < starts[0]) {
		return "", false
	}
	if len(starts) == 0 {
		separator := ""
		if text != "" {
			if strings.HasSuffix(text, "\n") {
				separator = "\n"
			} else {
				separator = "\n\n"
			}
		}
		return text + separator + block, true
	}
	return strings.Join(lines[:starts[0]], "") + block + strings.Join(lines[ends[0]+1:], ""), true
}

func hasBlock(existing, style string) bool {
	prefix := strings.SplitN(Markers[style].Begin, " (", 2)[0]
	for _, line := range strings.Split(existing, "\n") {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}

// splitLinesKeepEnds splits "\n"-terminated text into lines that each keep their
// trailing newline, without producing a spurious empty trailing element for a final
// trailing newline.
func splitLinesKeepEnds(text string) []string {
	parts := strings.SplitAfter(text, "\n")
	if len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	return parts
}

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

// mailboxAction returns the action that brings the project's mailbox root up to date
// with the configured roles, or nil when it already covers every handle.
func mailboxAction(root string, cfg *config.Config) *Action {
	handles := cfg.Handles()
	mailRoot := mail.Root(filepath.Join(root, project.MailName, cfg.Session))
	if mailRoot.Initialized() && len(mailRoot.Missing(handles)) == 0 {
		return nil
	}
	return &Action{
		Description: fmt.Sprintf("Initialize mailboxes %s/%s", project.MailName, cfg.Session),
		Path:        string(mailRoot),
		Run:         func() error { return mail.Init(mailRoot, handles) },
	}
}

// gitAction returns the action that turns a bare folder into a Git repository, or nil
// when root is already inside one (a monorepo subproject is left alone).
func gitAction(root, branch string) *Action {
	if project.WorktreeRoot(root) != "" {
		return nil
	}
	return &Action{
		Description: fmt.Sprintf("Initialize a Git repository on branch %s", branch),
		Path:        filepath.Join(root, ".git"),
		Run: func() error {
			cmd := exec.Command("git", "init", "-q", "-b", branch)
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			if err != nil {
				msg := strings.TrimSpace(string(out))
				if msg == "" {
					msg = err.Error()
				}
				return fmt.Errorf("git init failed: %s", msg)
			}
			return nil
		},
	}
}

// isOraiSource reports whether root is the Orai source checkout itself (its own module
// path is github.com/oXpace/orai), in which case it runs its own code and the "pin
// Orai" note does not apply.
func isOraiSource(root string) bool {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module")) == "github.com/oXpace/orai"
		}
	}
	return false
}

// misePinNote reports whether root pins Orai in a mise config; empty when it does (or
// when root does not need to, being the Orai source itself).
func misePinNote(root string) string {
	if isOraiSource(root) {
		return ""
	}
	for _, name := range miseFiles {
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var doc map[string]any
		if err := toml.Unmarshal(data, &doc); err != nil {
			return fmt.Sprintf("%s is not valid TOML; cannot check the Orai pin", name)
		}
		tools, _ := doc["tools"].(map[string]any)
		for key := range tools {
			if !strings.HasPrefix(key, "github:") {
				continue
			}
			if strings.HasSuffix(strings.TrimRight(key, "/"), "/orai") {
				return ""
			}
		}
	}
	return fmt.Sprintf("This project's mise.toml does not list Orai. Add it with `mise use %s` (latest; `orai upgrade` moves it on)", InstallSpec)
}

func resolveRoot(root string) (string, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		return real, nil
	}
	return abs, nil
}

// Plan returns every action `orai setup` would take on root, in application order, plus
// advisory notes. It writes nothing. When any conflict is found, it returns a *Conflict
// listing every one found (not just the first) and no actions.
//
// Roles (the preset's, then opts.Roles) are declared in a new orai.toml, or appended to
// an existing one as new [roles.<name>] tables; a role the file already declares is
// left as it is. Each newly declared role gets a guide file unless one exists.
func Plan(root string, opts Options) ([]Action, []string, error) {
	root, err := resolveRoot(root)
	if err != nil {
		return nil, nil, err
	}
	if opts.Branch == "" {
		opts.Branch = DefaultBranch
	}
	preset, err := ResolvePreset(opts.Preset)
	if err != nil {
		return nil, nil, &Conflict{[]string{err.Error()}}
	}

	var actions []Action
	var notes []string
	var conflicts []string

	if initialize := gitAction(root, opts.Branch); initialize != nil {
		actions = append(actions, *initialize)
	}

	regular := func(rel string) (string, bool) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if fi, err := os.Lstat(p); err == nil && fi.Mode()&os.ModeSymlink != 0 {
			conflicts = append(conflicts, rel+" is a symlink; refusing to write through it")
			return "", false
		}
		if fi, err := os.Stat(p); err == nil && !fi.Mode().IsRegular() {
			conflicts = append(conflicts, rel+" exists and is not a file")
			return "", false
		}
		return p, true
	}

	// Existing declaration, if any. An invalid one is a conflict; nothing is added to it.
	configPath := filepath.Join(root, project.ConfigName)
	var existingText string
	var existing *config.Config
	hasConfig := false
	if info, err := os.Stat(configPath); err == nil && !info.IsDir() {
		data, rerr := os.ReadFile(configPath)
		if rerr != nil {
			return nil, nil, rerr
		}
		hasConfig, existingText = true, string(data)
		if existing, err = config.Parse(data); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("%s is invalid: %v", project.ConfigName, err))
		}
	}

	// This computer's own settings, if any. They are read to know what is in effect and
	// written only for `--local`; the shared file above is validated by itself first.
	var localText string
	hasLocal, localBroken := false, false
	if data, err := os.ReadFile(filepath.Join(root, config.LocalName)); err == nil {
		hasLocal, localText = true, string(data)
	}
	inEffect := func(sharedText string, shared *config.Config) *config.Config {
		if shared == nil || !hasLocal || localBroken {
			return shared
		}
		merged, err := config.Overlay([]byte(sharedText), []byte(localText))
		if err != nil {
			localBroken = true
			conflicts = append(conflicts, strings.Replace(err.Error(), config.LocalName, config.LocalName+" is invalid", 1))
			return shared
		}
		return merged
	}
	effective := inEffect(existingText, existing)

	// Resolve the requested roles against what is already declared. Whether the project
	// folder is taken decides a new role's default worktree, which is written down: for
	// a shared role only the shared roles count, or one computer's local file would
	// change what everyone gets.
	rootTaken := false
	placed := existing
	if opts.Local {
		placed = effective
	}
	if placed != nil {
		for _, role := range placed.Roles {
			rootTaken = rootTaken || role.Worktree == "."
		}
	}
	var added []RoleSpec
	seen := map[string]bool{}
	for _, role := range append(append([]RoleSpec{}, preset.Roles...), opts.Roles...) {
		if seen[role.Name] {
			conflicts = append(conflicts, fmt.Sprintf("role %s is requested twice", role.Name))
			continue
		}
		seen[role.Name] = true
		if effective != nil {
			if declared, ok := effective.Roles[role.Name]; ok {
				if declared.Provider != role.Provider {
					where := project.ConfigName
					if effective.FromLocal("roles." + role.Name + ".provider") {
						where = config.LocalName
					}
					conflicts = append(conflicts, fmt.Sprintf("role %s is already declared with provider %s; edit %s to change it",
						role.Name, declared.Provider, where))
				}
				continue
			}
		}
		if role.Worktree == "" {
			role.Worktree = ".worktrees/" + role.Name
			if !rootTaken {
				role.Worktree = "."
			}
		}
		rootTaken = rootTaken || role.Worktree == "."
		if _, ok := preset.Guides[role.Name]; ok {
			role.Guide = guidePath(role.Name)
		}
		added = append(added, role)
	}

	// Roles asked for with --local go to this computer's file; the shared one gets none.
	shared := added
	if opts.Local {
		shared = nil
	}
	configText := existingText
	switch {
	case !hasConfig:
		leader := ""
		if given, ok := preset.Names["leader"]; ok {
			leader = given
			declared := given == config.UserHandle
			for _, role := range shared {
				declared = declared || role.Name == given
			}
			if !declared {
				leader = ""
				notes = append(notes, fmt.Sprintf("the leader %s is not declared yet: declare it, then add `leader = %q` to %s so role sessions are told", given, given, project.ConfigName))
			}
		}
		configText = newConfig(shared, leader)
		if p, ok := regular(project.ConfigName); ok {
			actions = append(actions, Action{Description: "Create " + project.ConfigName, Path: p, Data: []byte(configText), Mode: 0o644})
		}
	case existing != nil && len(shared) > 0:
		names := make([]string, len(shared))
		for i, role := range shared {
			configText = strings.TrimRight(configText, "\n") + "\n\n" + roleTable(role)
			names[i] = role.Name
		}
		if _, err := config.Parse([]byte(configText)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot add role(s) %s to %s automatically (%v); declare them by hand",
				strings.Join(names, ", "), project.ConfigName, err))
			configText = existingText
		} else if p, ok := regular(project.ConfigName); ok {
			actions = append(actions, Action{
				Description: fmt.Sprintf("Add role(s) %s to %s", strings.Join(names, ", "), project.ConfigName),
				Path:        p, Data: []byte(configText), Mode: 0o644, Backup: true,
			})
		}
	}
	if !hasConfig {
		if _, err := config.Parse([]byte(configText)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot declare the requested roles: %v", err))
		}
	}

	target, linked := LinkedSkill(root)
	if linked {
		note := SkillDir + " links to " + target + "; Orai writes nothing through the link"
		if stale := StaleLinkedSkill(root); len(stale) > 0 {
			note += ", and " + strings.Join(stale, ", ") + " differ from this Orai's: update the skill where the link is managed (for mise skills, `mise skills upgrade` then `mise skills sync`)"
		}
		notes = append(notes, note)
	}
	for _, file := range SkillFiles {
		if linked {
			break
		}
		wanted := Template(file.Template)
		path, ok := regular(file.Rel)
		if !ok {
			continue
		}
		current, err := os.ReadFile(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			actions = append(actions, Action{Description: "Create " + file.Rel, Path: path, Data: []byte(wanted), Mode: 0o644, Guidance: true})
		case err != nil:
			// A file that is there but cannot be read is left as it is.
		case string(current) == wanted:
		case strings.Contains(string(current), generatedMark):
			actions = append(actions, Action{Description: "Update generated " + file.Rel, Path: path, Data: []byte(wanted), Mode: 0o644, Backup: true, Guidance: true})
		default:
			conflicts = append(conflicts, file.Rel+" exists and was not generated by Orai")
		}
	}

	for _, rel := range RetiredSkillFiles {
		if linked {
			break
		}
		path, ok := regular(rel)
		if !ok {
			continue
		}
		if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), generatedMark) {
			actions = append(actions, Action{Description: "Retire generated " + rel + " (moved into the backup)", Path: path, Remove: true, Guidance: true})
		}
	}

	linkPath := filepath.Join(root, ClaudeSkillLink)
	if fi, err := os.Lstat(linkPath); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		if target, rerr := os.Readlink(linkPath); rerr == nil && target != ClaudeSkillTarget {
			conflicts = append(conflicts, fmt.Sprintf("%s points to %s, not %s", ClaudeSkillLink, target, ClaudeSkillTarget))
		}
	} else if err == nil {
		conflicts = append(conflicts, ClaudeSkillLink+" exists and is not the Orai skill link")
	} else {
		actions = append(actions, Action{
			Description: fmt.Sprintf("Link %s -> %s for Claude Code", ClaudeSkillLink, ClaudeSkillTarget),
			Path:        linkPath,
			Symlink:     ClaudeSkillTarget,
		})
	}

	cfg := parsedConfig(configText)
	if opts.Local && len(added) > 0 && cfg != nil && !localBroken {
		text, names := localText, make([]string, len(added))
		if !hasLocal {
			text = localHeader
		}
		for i, role := range added {
			text = strings.TrimRight(text, "\n") + "\n\n" + roleTable(role)
			names[i] = role.Name
		}
		if _, err := config.Overlay([]byte(configText), []byte(text)); err != nil {
			conflicts = append(conflicts, fmt.Sprintf("cannot add role(s) %s to %s automatically (%v); declare them by hand",
				strings.Join(names, ", "), config.LocalName, err))
		} else if p, ok := regular(config.LocalName); ok {
			description := fmt.Sprintf("Create %s with role(s) %s (this computer only)", config.LocalName, strings.Join(names, ", "))
			if hasLocal {
				description = fmt.Sprintf("Add role(s) %s to %s (this computer only)", strings.Join(names, ", "), config.LocalName)
			}
			actions = append(actions, Action{Description: description, Path: p, Data: []byte(text), Mode: 0o644, Backup: hasLocal})
			hasLocal, localText = true, text
		}
	}
	// cfg is what the repository shares and decides what is committed (.gitignore);
	// applied is what this computer runs with and decides what is prepared here.
	applied := inEffect(configText, cfg)

	// Role guides are the project's (2026-12-13 decision A): Orai writes a preset's example
	// guide once, when the role is added, and never writes to a guide again. The Orai
	// block earlier versions kept in every guide is taken out, with a backup.
	if applied != nil {
		addedGuide := map[string]bool{}
		for _, role := range added {
			if role.Guide != "" {
				addedGuide[role.Name] = true
			}
		}
		guides := map[string]bool{}
		generated := map[string]bool{"AGENTS.md": true, "CLAUDE.md": true}
		for _, file := range SkillFiles {
			generated[file.Rel] = true
		}
		for _, name := range applied.RoleNames() {
			role := applied.Roles[name]
			if role.Guide == "" || guides[role.Guide] {
				continue // two roles may share one guide; it is planned once
			}
			guides[role.Guide] = true
			if generated[role.Guide] {
				conflicts = append(conflicts, fmt.Sprintf("role %s's guide %s is a file Orai generates; give it its own guide", name, role.Guide))
				continue
			}
			p, ok := regular(role.Guide)
			if !ok {
				continue
			}
			if data, err := os.ReadFile(p); err == nil {
				if cleaned, found := withoutBlock(string(data), "md"); found {
					actions = append(actions, Action{Description: "Remove the Orai block from " + role.Guide + " (role guides are the project's; the shared rules are in AGENTS.md and the skill)",
						Path: p, Data: []byte(cleaned), Mode: 0o644, Backup: true, Guidance: true})
				}
			} else if _, err := os.Stat(p); err != nil && addedGuide[name] {
				spec := RoleSpec{Name: name, Provider: role.Provider, Worktree: role.Worktree}
				actions = append(actions, Action{Description: "Create " + role.Guide + " (an example to rewrite; Orai does not write to it again)",
					Path: p, Data: []byte(roleGuide(preset, spec)), Mode: 0o644})
			}
		}
	}

	if applied != nil && applied.Shelf != nil {
		folderSet := map[string]bool{}
		for _, folder := range applied.Shelf.Collections {
			folderSet[folder] = true
		}
		folders := make([]string, 0, len(folderSet))
		for folder := range folderSet {
			folders = append(folders, folder)
		}
		sort.Strings(folders)
		for _, folder := range folders {
			if _, err := os.Stat(filepath.Join(root, folder)); err != nil {
				// OpenSpec's own folders hold only what OpenSpec reads; a starter page there
				// would be taken for a spec. An empty marker keeps the folder in Git.
				if _, inside := config.Within(config.OpenSpecDir, folder); inside {
					if p, ok := regular(folder + "/.gitkeep"); ok {
						actions = append(actions, Action{Description: "Create " + folder + "/.gitkeep", Path: p, Data: []byte{}, Mode: 0o644})
					}
					continue
				}
				if p, ok := regular(folder + "/README.md"); ok {
					actions = append(actions, Action{
						Description: fmt.Sprintf("Create %s/README.md (shelf starter page)", folder),
						Path:        p,
						Data:        []byte(Template("docs-readme.md")),
						Mode:        0o644,
					})
				}
			}
		}
	}

	// OpenSpec keeps an existing config.yaml when `openspec init` runs later, so the
	// starter rules written here survive it. The file is the project's from then on.
	if applied != nil && applied.OpenSpec != nil {
		if p, ok := regular(OpenSpecConfig); ok {
			lifecycle := Template("openspec-lifecycle.yaml")
			data, err := os.ReadFile(p)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				starter := Template("openspec-config.yaml")
				text, _ := ManagedBlock(&starter, lifecycle, "hash")
				actions = append(actions, Action{Description: "Create " + OpenSpecConfig + " (test-first starter rules and the Orai lifecycle action)",
					Path: p, Data: []byte(text), Mode: 0o644})
			case err != nil:
			case ownLifecycle(string(data)):
				notes = append(notes, OpenSpecConfig+" declares its own lifecycle, so Orai adds none; to report finished work from role sessions and check owned documents before archiving, add the orai-report and orai-docs actions under it as docs/operations.md (OpenSpec) shows")
			default:
				current := string(data)
				freed := FreeOpenSpecKeys(current)
				updated, valid := ManagedBlock(&freed, lifecycle, "hash")
				switch {
				case !valid:
					conflicts = append(conflicts, OpenSpecConfig+" has an unbalanced or duplicated orai block; fix it by hand")
				case updated != current:
					verb := "Add the Orai lifecycle block to "
					if hasBlock(current, "hash") {
						verb = "Update the Orai lifecycle block in "
					}
					actions = append(actions, Action{Description: verb + OpenSpecConfig, Path: p, Data: []byte(updated), Mode: 0o644, Backup: true, Guidance: true})
				}
			}
		}
	}

	if applied != nil && len(applied.Roles) > 0 {
		if action := mailboxAction(root, applied); action != nil {
			actions = append(actions, *action)
		}
	}

	if applied != nil {
		wt, wtNotes := roleWorkspaces(root, applied, initializing(actions), regular)
		actions = append(actions, wt...)
		notes = append(notes, wtNotes...)
	}

	blocks := []struct{ Rel, Body, Style string }{
		{"AGENTS.md", Template("agents-block.md"), "md"},
		{".gitignore", strings.Join(ignoreLines(cfg), "\n"), "hash"},
	}
	// Role guides are shared through the repository now. A block an earlier version wrote
	// to ignore them is kept, empty, so the next setup still finds its markers.
	if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(AgentsIgnore))); err == nil && hasBlock(string(data), "hash") {
		blocks = append(blocks, struct{ Rel, Body, Style string }{AgentsIgnore, "", "hash"})
	}
	if missing := untrackedGuides(root, cfg); len(missing) > 0 {
		notes = append(notes, "Commit the role guides so every computer shares them: git add "+strings.Join(missing, " "))
	}
	// What only this computer's settings add (a local role's worktree, say) cannot go in
	// the committed .gitignore, so it is ignored through the repository's own exclude file.
	// A block written earlier is kept current, down to empty once nothing local needs it.
	extra := localIgnoreLines(cfg, applied)
	written := false
	if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(LocalExclude))); err == nil {
		written = hasBlock(string(data), "hash")
	}
	if info, err := os.Stat(filepath.Join(root, ".git")); err == nil && info.IsDir() {
		if len(extra) > 0 || written {
			blocks = append(blocks, struct{ Rel, Body, Style string }{LocalExclude, strings.Join(extra, "\n"), "hash"})
		}
	} else if len(extra) > 0 {
		notes = append(notes, fmt.Sprintf("Keep these out of Git yourself (they come from %s): %s", config.LocalName, strings.Join(extra, " ")))
	}
	for _, block := range blocks {
		p, ok := regular(block.Rel)
		if !ok {
			continue
		}
		var existing *string
		if data, err := os.ReadFile(p); err == nil {
			s := string(data)
			existing = &s
		}
		updated, valid := ManagedBlock(existing, block.Body, block.Style)
		if !valid {
			conflicts = append(conflicts, block.Rel+" has an unbalanced or duplicated orai block; fix it by hand")
			continue
		}
		if existing == nil || updated != *existing {
			verb := "Create"
			if existing != nil {
				if hasBlock(*existing, block.Style) {
					verb = "Update the Orai block in"
				} else {
					verb = "Add the Orai block to"
				}
			}
			actions = append(actions, Action{
				Description: verb + " " + block.Rel,
				Path:        p,
				Data:        []byte(updated),
				Mode:        0o644,
				Backup:      existing != nil,
				Guidance:    block.Rel == "AGENTS.md",
			})
		}
	}

	if claudePath, ok := regular("CLAUDE.md"); ok {
		if _, err := os.Stat(claudePath); err != nil {
			actions = append(actions, Action{Description: "Create CLAUDE.md importing AGENTS.md", Path: claudePath, Data: []byte("@AGENTS.md\n"), Mode: 0o644})
		} else if data, rerr := os.ReadFile(claudePath); rerr == nil && !strings.Contains(string(data), "AGENTS.md") {
			notes = append(notes, "CLAUDE.md does not reference AGENTS.md; add `@AGENTS.md` so Claude sees the Orai block")
		}
	}

	localPath := filepath.Join(root, project.StateName, "project.json")
	recorded, _ := state.ReadJSON(localPath)
	recordedRoot, _ := recorded["root"].(string)
	if recorded == nil || recordedRoot != root {
		if recorded != nil {
			notes = append(notes, fmt.Sprintf("Local state was recorded for %v; saved sessions will need --fresh", recorded["root"]))
		}
		value := struct {
			Root          string `json:"root"`
			InitializedBy string `json:"initialized_by"`
			InitializedAt string `json:"initialized_at"`
		}{Root: root, InitializedBy: version.String(), InitializedAt: time.Now().Format("2006-01-02T15:04:05-07:00")}
		data := state.JSONBytes(value)
		verb := "Create"
		if recorded != nil {
			verb = "Re-bind"
		}
		actions = append(actions, Action{
			Description: verb + " local state " + project.StateName + "/project.json",
			Path:        localPath,
			Data:        data,
			Mode:        0o600,
		})
	}

	if pin := misePinNote(root); pin != "" {
		notes = append(notes, pin)
	}

	if len(conflicts) > 0 {
		return nil, nil, &Conflict{conflicts}
	}
	return actions, notes, nil
}

// Apply carries out actions in order and records them as one backup run (see
// ApplyRecorded); the run's manifest is written when anything changed.
func Apply(root string, actions []Action, done func(Action)) error {
	run := backup.New(root, version.String())
	err := ApplyRecorded(root, actions, run, done)
	if closeErr := run.Close(); err == nil {
		err = closeErr
	}
	return err
}

// ApplyRecorded carries out actions in order. Each write is atomic; the plan as a whole
// is not (a later action can still fail after earlier ones succeeded). Shared project
// folders get normal permissions; anything under the project's state directory (.orai)
// stays private (0700 dirs, 0600 files by default, or an action's own Mode). Every
// change is recorded in run: a file replaced is kept there first, so `orai setup
// --restore` can put it back. done is called once per action, only after that action
// has fully succeeded.
func ApplyRecorded(root string, actions []Action, run *backup.Run, done func(Action)) error {
	for _, action := range actions {
		rel, err := filepath.Rel(root, action.Path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		underState := false
		for _, p := range parts {
			if p == project.StateName {
				underState = true
				break
			}
		}
		if action.Worktree != "" {
			cmd := exec.Command("git", append([]string{"-C", root, "worktree", "add"}, action.WorktreeArgs...)...)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git worktree add %s: %v: %s", action.Path, err, strings.TrimSpace(string(out)))
			}
			if err := run.Worktree(action.Path, action.Worktree); err != nil {
				return err
			}
			if done != nil {
				done(action)
			}
			continue
		}
		if action.Remove {
			if err := run.Move(action.Path); err != nil {
				return err
			}
			if done != nil {
				done(action)
			}
			continue
		}
		kept := ""
		_, statErr := os.Lstat(action.Path)
		existed := statErr == nil
		if existed && action.Run == nil {
			if kept, err = run.Save(action.Path); err != nil {
				return err
			}
		}
		if !underState {
			if err := os.MkdirAll(filepath.Dir(action.Path), 0o777); err != nil {
				return err
			}
		}
		switch {
		case action.Run != nil:
			if err := action.Run(); err != nil {
				return err
			}
			if err := run.Ran(action.Description, "not undone by --restore"); err != nil {
				return err
			}
		case action.Symlink != "":
			if err := os.Symlink(action.Symlink, action.Path); err != nil {
				return err
			}
			if err := run.Created(action.Path, []byte(action.Symlink)); err != nil {
				return err
			}
		default:
			mode := action.Mode
			if mode == 0 {
				mode = 0o644
			}
			if info, err := os.Stat(action.Path); err == nil {
				mode = info.Mode().Perm()
			}
			if underState {
				if err := state.AtomicWrite(action.Path, action.Data, mode); err != nil {
					return err
				}
			} else {
				if err := state.WriteReplace(action.Path, action.Data, mode); err != nil {
					return err
				}
			}
			if existed {
				err = run.Changed(action.Path, backup.OpUpdate, kept, action.Data)
			} else {
				err = run.Created(action.Path, action.Data)
			}
			if err != nil {
				return err
			}
		}
		if done != nil {
			done(action)
		}
	}
	return nil
}

// RoleBranch is the branch setup checks a role's own worktree out on.
func RoleBranch(role string) string { return "orai/" + role }

// initializing reports a plan that starts with `git init`: there is no commit yet.
func initializing(actions []Action) bool {
	return len(actions) > 0 && actions[0].Run != nil && strings.HasPrefix(actions[0].Description, "Initialize")
}

// gitIn runs git in dir; tests use real repositories.
func gitIn(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// roleWorkspaces plans each role's own workspace (create-role-worktrees,
// role-mise-environment): the git worktree on orai/<role> when the folder is missing,
// the .miserc.local.toml there that selects the role's mise environment, and the role's
// mise.<role>.toml when the project uses mise and has none. A role in the project folder
// (worktree ".") gets its environment in role sessions only: a selection file there
// would apply to every shell in the main checkout.
func roleWorkspaces(root string, cfg *config.Config, noCommit bool, regular func(string) (string, bool)) ([]Action, []string) {
	var actions []Action
	var notes []string
	top, gitErr := gitIn(root, "rev-parse", "--show-toplevel")
	if resolved, err := filepath.EvalSymlinks(top); err == nil {
		top = resolved
	}
	isTop := gitErr == nil && top == root
	hasHead := false
	if isTop && !noCommit {
		_, err := gitIn(root, "rev-parse", "--verify", "--quiet", "HEAD")
		hasHead = err == nil
	}
	usesMise := false
	for _, name := range []string{"mise.toml", ".mise.toml", "mise.local.toml", ".config/mise.toml", ".mise/config.toml"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			usesMise = true
		}
	}
	names := cfg.RoleNames()
	for _, name := range names {
		role := cfg.Roles[name]
		if usesMise {
			if p, ok := regular(roleenv.File(name)); ok {
				if _, err := os.Stat(p); err != nil {
					actions = append(actions, Action{Description: "Create " + roleenv.File(name) + " (role " + name + "'s mise environment; commit it)", Path: p, Data: []byte(roleenv.Stub(name)), Mode: 0o644})
				}
			}
		}
		if role.Worktree == "" || role.Worktree == "." {
			continue
		}
		dir := filepath.Join(root, filepath.FromSlash(role.Worktree))
		_, statErr := os.Stat(dir)
		exists := statErr == nil
		if !exists {
			switch {
			case !isTop && !noCommit:
				continue // not a git project (or a subfolder of one): the role's folder is the user's to make
			case !hasHead:
				notes = append(notes, "Make the first commit, then `orai setup` adds the worktree "+role.Worktree+" for role "+name)
				continue
			}
			branch := RoleBranch(name)
			args := []string{dir, branch}
			how := "existing branch " + branch
			if _, err := gitIn(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
				if _, rerr := gitIn(root, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch); rerr == nil {
					args, how = []string{"--track", "-b", branch, dir, "origin/" + branch}, "new branch "+branch+" tracking origin/"+branch
				} else {
					args, how = []string{"-b", branch, dir, "HEAD"}, "new branch "+branch+" from HEAD"
				}
			}
			actions = append(actions, Action{Description: "Add worktree " + role.Worktree + " for role " + name + " (" + how + ")",
				Path: dir, Worktree: branch, WorktreeArgs: args})
		}
		rel := strings.TrimSuffix(filepath.ToSlash(role.Worktree), "/") + "/" + roleenv.Miserc
		p, ok := regular(rel)
		if !ok {
			continue
		}
		var current []byte
		if exists {
			current, _ = os.ReadFile(p)
		}
		wanted := roleenv.MisercText(roleenv.MisercEnv(current), names, name)
		if string(current) != wanted {
			verb := "Create "
			if len(current) > 0 {
				verb = "Update "
			}
			actions = append(actions, Action{Description: verb + rel + " (selects role " + name + "'s mise environment there)", Path: p, Data: []byte(wanted), Mode: 0o644, Backup: len(current) > 0})
		}
	}
	return actions, notes
}
