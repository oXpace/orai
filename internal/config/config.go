// Package config parses the shared project declaration (orai.toml): schema, relative
// paths, roles and integrations. Only portable facts live here; PIDs, UUIDs, absolute
// paths and caches are local state.
package config

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	// Schema is the orai.toml schema this version reads and writes. Schema 1 (Orai 0.3
	// and earlier) is no longer read; Parse names the two-line edit instead.
	Schema     = 2
	UserHandle = "user"
	// The shelf engines. The built-in keyword search is the standard and QMD is opt-in.
	// An empty Shelf.Engine means orai.toml names none (see shelf.UsesQMD).
	EngineBuiltIn = "builtin"
	EngineQMD     = "qmd"
	// LocalName is the optional file next to orai.toml that holds this computer's own
	// settings. It is not committed, and is applied over orai.toml (see Overlay).
	LocalName = "orai.local.toml"
	// DefaultPattern takes every Markdown file under a collection folder.
	DefaultPattern = "**/*.md"
)

var (
	Providers    = []string{"codex", "claude"}
	ShelfEngines = []string{EngineBuiltIn, EngineQMD}
	// Role names double as CLI aliases (`orai <role>`) and mailbox handles. Former or
	// likely command names stay reserved so a role never shadows one.
	Reserved = map[string]bool{
		"setup": true, "run": true, "status": true, "doctor": true, "msg": true, "shelf": true, "wiki": true,
		"version": true, "help": true, "_capture": true, "_channel": true, UserHandle: true, "orai": true, "all": true,
		"init": true, "inbox": true, "send": true, "reply": true, "qmd": true, "codegraph": true,
		"search": true, "read": true, "code": true, "openspec": true, "job": true, "todo": true, "review": true, "role": true,
		"trace": true, "board": true, "handoff": true, "upgrade": true,
	}
	NamePattern       = regexp.MustCompile(`^[a-z][a-z0-9-]{0,30}$`)
	sessionPattern    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
	collectionPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)
)

type Error struct{ msg string }

func (e *Error) Error() string { return e.msg }

func errorf(format string, args ...any) error { return &Error{fmt.Sprintf(format, args...)} }

type Role struct {
	Name     string
	Provider string
	Worktree string
	Guide    string // "" when not set
	Model    string
	Effort   string
	Branch   string
}

// Codegraph declares the code graph. Telemetry is CodeGraph's own usage reporting, off
// in role sessions and their codegraph server unless the project turns it on.
type Codegraph struct {
	SmokeSymbol string
	Telemetry   bool
}

// OpenSpec declares the project's specs as OpenSpec (Fission-AI/OpenSpec) keeps them
// under openspec/. Telemetry is OpenSpec's own usage reporting, off in role sessions and
// in Orai's own runs of the tool unless the project turns it on.
type OpenSpec struct{ Telemetry bool }

// DocOwners maps a path pattern (a git glob from the project root, such as
// "internal/cli/**") to the documents that describe what it matches: when the paths
// change and the documents do not, doctor names the documents ([docs.owners]).
// A document may name one section: "docs/operations.md#Heading".
type DocOwners map[string][]string

// OpenSpecDir is where OpenSpec keeps the project's specs and changes, and SpecsDir the
// specs themselves (one folder per capability).
const (
	OpenSpecDir   = "openspec"
	OpenSpecSpecs = OpenSpecDir + "/specs"
)

type Config struct {
	Schema  int // as written in the file; always Schema
	Name    string
	Session string
	// Leader is who sets specs and takes the decisions roles cannot (a declared role or
	// the user); "" when orai.toml names none. Role guides carry it in their Orai block.
	Leader    string
	Roles     map[string]Role
	Shelf     *Shelf
	Codegraph *Codegraph
	OpenSpec  *OpenSpec
	DocOwners DocOwners // nil when orai.toml has no [docs.owners]
	DocIgnore []string  // path patterns whose changes ask nothing of a document ([docs] ignore)
	Jobs      *Jobs     // nil when orai.toml has no [jobs]
	// LocalFile is the local settings file that was applied over orai.toml ("" when
	// there is none), and LocalKeys the settings it set, as dotted paths such as
	// "roles.pm.model" (a table the shared file lacks is named once, as a whole).
	LocalFile string
	LocalKeys []string
}

// FromLocal reports whether key, or a table that contains it, was set by the local file.
func (c *Config) FromLocal(key string) bool {
	for _, local := range c.LocalKeys {
		if key == local || strings.HasPrefix(key, local+".") {
			return true
		}
	}
	return false
}

// LocalUnder returns what the local file set inside the table at prefix, relative to
// it: "roles.pm" gives ["model"], and ["."] when the whole table is local.
func (c *Config) LocalUnder(prefix string) []string {
	var keys []string
	for _, local := range c.LocalKeys {
		switch {
		case local == prefix || strings.HasPrefix(prefix, local+"."):
			return []string{"."}
		case strings.HasPrefix(local, prefix+"."):
			keys = append(keys, strings.TrimPrefix(local, prefix+"."))
		}
	}
	return keys
}

// Handles returns the mailbox handles: roles in name order, then the user.
func (c *Config) Handles() []string {
	return append(c.RoleNames(), UserHandle)
}

func (c *Config) RoleNames() []string {
	names := make([]string, 0, len(c.Roles))
	for name := range c.Roles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (c *Config) Providers() map[string]bool {
	used := map[string]bool{}
	for _, role := range c.Roles {
		used[role.Provider] = true
	}
	return used
}

func parseRole(name string, value any) (Role, error) {
	where := "roles." + name
	if !NamePattern.MatchString(name) || Reserved[name] {
		return Role{}, errorf("%s: role names must match %s and not be a reserved word", where, NamePattern)
	}
	t, err := table(value, where, "provider", "worktree", "guide", "model", "effort", "branch")
	if err != nil {
		return Role{}, err
	}
	provider, _ := t["provider"].(string)
	if !contains(Providers, provider) {
		return Role{}, errorf("%s.provider must be one of: %s", where, strings.Join(Providers, ", "))
	}
	role := Role{Name: name, Provider: provider, Worktree: "."}
	if raw, ok := t["worktree"]; ok {
		// Sibling worktrees (../project-role) are allowed; absolute paths are not portable.
		if role.Worktree, err = relative(raw, where+".worktree", false); err != nil {
			return Role{}, err
		}
	}
	if raw, ok := t["guide"]; ok {
		if role.Guide, err = relative(raw, where+".guide", true); err != nil {
			return Role{}, err
		}
	}
	for key, target := range map[string]*string{"model": &role.Model, "effort": &role.Effort, "branch": &role.Branch} {
		if *target, err = optionalText(t, key, where+"."+key); err != nil {
			return Role{}, err
		}
	}
	return role, nil
}

// parseDocs reads [docs]: owners maps path patterns to the documents that describe them,
// and ignore lists path patterns whose changes do not count.
func parseDocs(value any) (DocOwners, []string, error) {
	d, err := table(value, "docs", "owners", "ignore")
	if err != nil {
		return nil, nil, err
	}
	var ignore []string
	if raw, ok := d["ignore"]; ok {
		items, isList := raw.([]any)
		if !isList {
			return nil, nil, errorf("docs.ignore must be a list of path patterns, such as [\"**/*_test.go\"]")
		}
		for _, item := range items {
			pattern, err := relative(item, "docs.ignore", true)
			if err != nil {
				return nil, nil, err
			}
			ignore = append(ignore, pattern)
		}
	}
	raw, ok := d["owners"]
	if !ok {
		return nil, ignore, nil
	}
	owners, isTable := raw.(map[string]any)
	if !isTable {
		return nil, nil, errorf("docs.owners must be a table of \"path pattern\" = [\"document\", ...]")
	}
	out := DocOwners{}
	for pattern, list := range owners {
		where := "docs.owners." + quoteKey(pattern)
		if _, err := relative(pattern, where, true); err != nil {
			return nil, nil, err
		}
		items, isList := list.([]any)
		if !isList || len(items) == 0 {
			return nil, nil, errorf("%s must be a list of documents, such as [\"README.md\"]", where)
		}
		for _, item := range items {
			doc, err := relative(item, where, true)
			if err != nil {
				return nil, nil, err
			}
			if file, heading, isSection := strings.Cut(doc, "#"); isSection && (file == "" || strings.TrimSpace(heading) == "") {
				return nil, nil, errorf("%s: %q must be a document or a section of one, such as \"docs/guide.md#Heading\"", where, doc)
			}
			out[pattern] = append(out[pattern], doc)
		}
	}
	return out, ignore, nil
}

// validate checks a decoded declaration (one file, or two already merged).
func validate(raw map[string]any) (*Config, error) {
	t, err := table(raw, "orai.toml", "schema", "name", "session", "leader", "roles", "integrations", "docs", "jobs")
	if err != nil {
		return nil, err
	}
	schema, _ := t["schema"].(int64)
	if schema == 1 {
		return nil, errorf("orai.toml: schema 1 is from Orai 0.3 or earlier and is no longer read: set `schema = %d` and rename `[integrations.wiki]` to `[integrations.shelf]` (also `[integrations.wiki.smoke]`)", Schema)
	}
	if schema != Schema {
		return nil, errorf("orai.toml: schema must be %d (found %v)", Schema, t["schema"])
	}
	cfg := &Config{Schema: int(schema), Session: "orai", Roles: map[string]Role{}}
	if raw, ok := t["session"]; ok {
		session, _ := raw.(string)
		if !sessionPattern.MatchString(session) {
			return nil, errorf("session must be a lowercase mailbox session name")
		}
		cfg.Session = session
	}
	if cfg.Name, err = optionalText(t, "name", "name"); err != nil {
		return nil, err
	}
	if raw, ok := t["roles"]; ok {
		roles, isTable := raw.(map[string]any)
		if !isTable {
			return nil, errorf("roles must be a table")
		}
		for name, value := range roles {
			if cfg.Roles[name], err = parseRole(name, value); err != nil {
				return nil, err
			}
		}
	}
	if cfg.Leader, err = optionalText(t, "leader", "leader"); err != nil {
		return nil, err
	}
	if _, declared := cfg.Roles[cfg.Leader]; cfg.Leader != "" && cfg.Leader != UserHandle && !declared {
		return nil, errorf("leader %q must be a declared role or %q", cfg.Leader, UserHandle)
	}
	if raw, ok := t["integrations"]; ok {
		key := "shelf"
		integrations, err := table(raw, "integrations", key, "codegraph", "openspec")
		if err != nil {
			return nil, err
		}
		if value, ok := integrations[key]; ok {
			if cfg.Shelf, err = parseShelf(value, "integrations."+key); err != nil {
				return nil, err
			}
		}
		if value, ok := integrations["codegraph"]; ok {
			c, err := table(value, "integrations.codegraph", "smoke_symbol", "telemetry")
			if err != nil {
				return nil, err
			}
			cfg.Codegraph = &Codegraph{}
			if cfg.Codegraph.SmokeSymbol, err = optionalText(c, "smoke_symbol", "integrations.codegraph.smoke_symbol"); err != nil {
				return nil, err
			}
			if raw, present := c["telemetry"]; present {
				on, isBool := raw.(bool)
				if !isBool {
					return nil, errorf("integrations.codegraph.telemetry must be true or false")
				}
				cfg.Codegraph.Telemetry = on
			}
		}
		if value, ok := integrations["openspec"]; ok {
			o, err := table(value, "integrations.openspec", "telemetry")
			if err != nil {
				return nil, err
			}
			cfg.OpenSpec = &OpenSpec{}
			if raw, present := o["telemetry"]; present {
				on, isBool := raw.(bool)
				if !isBool {
					return nil, errorf("integrations.openspec.telemetry must be true or false")
				}
				cfg.OpenSpec.Telemetry = on
			}
		}
	}
	if raw, ok := t["jobs"]; ok {
		if cfg.Jobs, err = parseJobs(raw); err != nil {
			return nil, err
		}
	}
	if raw, ok := t["docs"]; ok {
		if cfg.DocOwners, cfg.DocIgnore, err = parseDocs(raw); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}
