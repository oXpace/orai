// Package config parses the shared project declaration (orai.toml): schema, relative
// paths, roles and integrations. Only portable facts live here; PIDs, UUIDs, absolute
// paths and caches are local state.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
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

// Smoke is a query whose expected document proves the shelf serves this project.
type Smoke struct{ Lex, Vec, Expect string }

type Shelf struct {
	Engine string
	// AutoSyncOff is `autosync = false`: role sessions do not keep a QMD index in step.
	AutoSyncOff bool
	Collections map[string]string // name -> relative folder
	Patterns    map[string]string // name -> file pattern inside the folder (DefaultPattern unless set)
	Port        int               // 0 = derived from the project id
	EmbedModel  string
	Smoke       *Smoke
	// Context says what the documents under a folder are for: project-relative path ->
	// one line, which search results then carry. nil when the table is absent, and Orai
	// then leaves whatever descriptions the index has alone.
	Context map[string]string
}

// Within reports whether folder is base or lies under it, and its path from base (""
// for base itself). Both are slash paths relative to the project root.
func Within(base, folder string) (string, bool) {
	base, folder = path.Clean(base), path.Clean(folder)
	switch {
	case folder == base:
		return "", true
	case base == ".":
		return folder, true
	case strings.HasPrefix(folder, base+"/"):
		return folder[len(base)+1:], true
	}
	return "", false
}

// ContextPlan turns the declared descriptions into what each collection holds: collection
// -> path inside it ("" for its root) -> text. A description is keyed by folder, not by
// collection, so it survives a change in how the folders are split into collections: it
// lands in every collection that contains the folder, and on the root of every
// collection the folder contains. Descriptions that meet on one root are joined from
// the outermost folder inwards, the order in which the engine reads nested ones.
func (s *Shelf) ContextPlan() map[string]map[string]string {
	folders := make([]string, 0, len(s.Context))
	for folder := range s.Context {
		folders = append(folders, folder)
	}
	sort.Slice(folders, func(i, j int) bool {
		if len(folders[i]) != len(folders[j]) {
			return len(folders[i]) < len(folders[j])
		}
		return folders[i] < folders[j]
	})
	plan := map[string]map[string]string{}
	for name, root := range s.Collections {
		for _, folder := range folders {
			inner, inside := Within(root, folder)
			if _, around := Within(folder, root); !inside && !around {
				continue
			}
			if plan[name] == nil {
				plan[name] = map[string]string{}
			}
			if earlier := plan[name][inner]; earlier != "" {
				plan[name][inner] = earlier + " / " + s.Context[folder]
			} else {
				plan[name][inner] = s.Context[folder]
			}
		}
	}
	return plan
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

// Jobs declares how `orai job run` shares the project: lanes with their own slots, the
// tasks each lane runs, and a task that summarizes a finished job's log.
type Jobs struct {
	Summary string          // a mise task; "" for none
	Lanes   map[string]Lane // "default" takes the tasks no lane names
	// Resources are shared by every lane and worktree of the project; a task takes all
	// it requires besides its lane's slot.
	Resources map[string]Resource
	Tasks     map[string]Task
	// YieldAfter is how long a job that requires resources may wait before younger jobs
	// stop taking the resources it requires (0: DefaultYieldAfter).
	YieldAfter time.Duration
	// Collect are glob patterns (from the job's folder, ** for any folders) of files a
	// job's task writes, copied into the job's record before its slots are let go.
	Collect []string
	// Budget limits the memory the jobs of this computer may reserve at once.
	Budget Budget
}

// Budget is [jobs.budget]: Memory in bytes (0: none), and whether new jobs that declare
// memory wait while the system reports memory pressure.
type Budget struct {
	Memory          int64
	PauseOnPressure bool
}

// Resource is a set of slots; Values, when given, names each slot (slot i is Values[i])
// and the job gets the value of the slot it took.
type Resource struct {
	Slots  int
	Values []string
}

// Task is what a task needs besides its lane: the resources it requires, by name.
type Task struct {
	Requires []string
	Memory   int64 // bytes the task is expected to use; reserved against the budget
}

// Patterns is [jobs] collect (none without [jobs]).
func (j *Jobs) Patterns() []string {
	if j == nil {
		return nil
	}
	return j.Collect
}

// Limits is [jobs.budget] (zero without [jobs]).
func (j *Jobs) Limits() Budget {
	if j == nil {
		return Budget{}
	}
	return j.Budget
}

// Memory is the memory task is expected to use (0 when not declared).
func (j *Jobs) Memory(task string) int64 {
	if j == nil {
		return 0
	}
	return j.Tasks[task].Memory
}

var sizePattern = regexp.MustCompile(`^\s*([0-9]+(?:\.[0-9]+)?)\s*(B|KiB|MiB|GiB|TiB|KB|MB|GB|TB)?\s*$`)

// ParseSize reads a size such as "8GiB", "512MiB" or "6GB" into bytes.
func ParseSize(text string) (int64, error) {
	m := sizePattern.FindStringSubmatch(text)
	if m == nil {
		return 0, fmt.Errorf("not a size: %q (such as \"8GiB\" or \"512MiB\")", text)
	}
	unit := map[string]float64{"": 1, "B": 1, "KiB": 1 << 10, "MiB": 1 << 20, "GiB": 1 << 30, "TiB": 1 << 40,
		"KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12}[m[2]]
	var n float64
	fmt.Sscan(m[1], &n)
	if n*unit < 1 {
		return 0, fmt.Errorf("a size must be more than zero: %q", text)
	}
	return int64(n * unit), nil
}

// DefaultYieldAfter is [jobs] yield_after when it is not set.
const DefaultYieldAfter = 2 * time.Minute

// Requires lists the resources task requires, sorted (the order they are taken in).
func (j *Jobs) Requires(task string) []string {
	if j == nil {
		return nil
	}
	names := append([]string(nil), j.Tasks[task].Requires...)
	sort.Strings(names)
	return names
}

// Yield is how long a job requiring resources waits before younger jobs yield to it.
func (j *Jobs) Yield() time.Duration {
	if j == nil || j.YieldAfter == 0 {
		return DefaultYieldAfter
	}
	return j.YieldAfter
}

// Lane is a set of job slots: Slots jobs of its tasks run at once, one per worktree
// when Slots is more than one.
type Lane struct {
	Slots int
	Tasks []string
}

// DefaultLane runs the tasks no lane names, one at a time unless it is declared.
const DefaultLane = "default"

// LaneOf names the lane of task and its slot count.
func (j *Jobs) LaneOf(task string) (string, int) {
	if j != nil {
		for name, lane := range j.Lanes {
			for _, t := range lane.Tasks {
				if t == task {
					return name, lane.Slots
				}
			}
		}
		if lane, ok := j.Lanes[DefaultLane]; ok {
			return DefaultLane, lane.Slots
		}
	}
	return DefaultLane, 1
}

// DocOwners maps a path pattern (a git glob from the project root, such as
// "internal/cli/**") to the documents that describe what it matches: when the paths
// change and the documents do not, doctor names the documents ([docs.owners]).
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

func table(value any, where string, allowed ...string) (map[string]any, error) {
	t, ok := value.(map[string]any)
	if !ok {
		return nil, errorf("%s must be a table", where)
	}
	allow := map[string]bool{}
	for _, key := range allowed {
		allow[key] = true
	}
	var unknown []string
	for key := range t {
		if !allow[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, errorf("%s: unknown key(s) %s", where, strings.Join(unknown, ", "))
	}
	return t, nil
}

func optionalText(t map[string]any, key, where string) (string, error) {
	value, present := t[key]
	if !present {
		return "", nil
	}
	return requiredText(value, where)
}

func requiredText(value any, where string) (string, error) {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", errorf("%s must be a non-empty string", where)
	}
	return text, nil
}

func relative(value any, where string, contained bool) (string, error) {
	text, err := requiredText(value, where)
	if err != nil {
		return "", err
	}
	if path.IsAbs(text) || strings.HasPrefix(text, "~") {
		return "", errorf("%s must be relative to the project root", where)
	}
	if contained {
		for _, part := range strings.Split(text, "/") {
			if part == ".." {
				return "", errorf("%s must stay inside the project root", where)
			}
		}
	}
	return text, nil
}

// quoteKey shows a table key the way orai.toml spells it when it needs quotes.
func quoteKey(key string) string {
	if collectionPattern.MatchString(key) {
		return key
	}
	return `"` + key + `"`
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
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

// filePattern validates a collection's file pattern: a glob relative to its folder, such
// as `*.md` (that folder only) or `**/*.md` (subfolders too).
func filePattern(value any, where string) (string, error) {
	pattern, _ := value.(string)
	if pattern == "" || strings.HasPrefix(pattern, "/") || strings.Contains(pattern, "\\") {
		return "", errorf("%s must be a file pattern relative to the folder, such as \"*.md\" or \"**/*.md\"", where)
	}
	// Commas and braces start alternatives too (QMD splits on commas and expands braces).
	for _, part := range strings.FieldsFunc(pattern, func(r rune) bool { return strings.ContainsRune("/,{}", r) }) {
		if strings.TrimSpace(part) == ".." {
			return "", errorf("%s must stay inside the collection folder", where)
		}
	}
	return pattern, nil
}

// parseJobs reads [jobs]: summary, yield_after, [jobs.lanes.<name>] (slots, tasks),
// [jobs.resources.<name>] (slots, values) and [jobs.tasks.<task>] (requires).
func parseJobs(value any) (*Jobs, error) {
	t, err := table(value, "jobs", "summary", "lanes", "resources", "tasks", "yield_after", "collect", "budget")
	if err != nil {
		return nil, err
	}
	jobs := &Jobs{Lanes: map[string]Lane{}, Resources: map[string]Resource{}, Tasks: map[string]Task{}}
	if jobs.Summary, err = optionalText(t, "summary", "jobs.summary"); err != nil {
		return nil, err
	}
	if text, err := optionalText(t, "yield_after", "jobs.yield_after"); err != nil {
		return nil, err
	} else if text != "" {
		d, err := time.ParseDuration(text)
		if err != nil || d <= 0 {
			return nil, errorf("jobs.yield_after must be a positive duration such as \"2m\", got %q", text)
		}
		jobs.YieldAfter = d
	}
	if err := parseResources(t, jobs); err != nil {
		return nil, err
	}
	if raw, present := t["collect"]; present {
		items, isList := raw.([]any)
		if !isList {
			return nil, errorf("jobs.collect must be a list of glob patterns, such as [\"build/test-results/**/*.xml\"]")
		}
		for _, item := range items {
			pattern, _ := item.(string)
			if strings.TrimSpace(pattern) == "" || filepath.IsAbs(pattern) || strings.HasPrefix(filepath.Clean(pattern), "..") {
				return nil, errorf("jobs.collect: %q must be a glob pattern inside the job's folder", pattern)
			}
			if _, err := filepath.Match(strings.ReplaceAll(pattern, "**", "x"), ""); err != nil {
				return nil, errorf("jobs.collect: %q: %v", pattern, err)
			}
			jobs.Collect = append(jobs.Collect, pattern)
		}
	}
	if raw, present := t["budget"]; present {
		b, err := table(raw, "jobs.budget", "memory", "pause_on_memory_pressure")
		if err != nil {
			return nil, err
		}
		if text, err := optionalText(b, "memory", "jobs.budget.memory"); err != nil {
			return nil, err
		} else if text != "" {
			if jobs.Budget.Memory, err = ParseSize(text); err != nil {
				return nil, errorf("jobs.budget.memory: %v", err)
			}
		}
		if raw, present := b["pause_on_memory_pressure"]; present {
			on, isBool := raw.(bool)
			if !isBool {
				return nil, errorf("jobs.budget.pause_on_memory_pressure must be true or false")
			}
			jobs.Budget.PauseOnPressure = on
		}
	}
	raw, ok := t["lanes"]
	if !ok {
		return jobs, nil
	}
	lanes, isTable := raw.(map[string]any)
	if !isTable {
		return nil, errorf("jobs.lanes must be a table of lanes, such as [jobs.lanes.device]")
	}
	owner := map[string]string{}
	for name, value := range lanes {
		where := "jobs.lanes." + quoteKey(name)
		if !NamePattern.MatchString(name) {
			return nil, errorf("%s: lane names must match %s", where, NamePattern)
		}
		l, err := table(value, where, "slots", "tasks")
		if err != nil {
			return nil, err
		}
		lane := Lane{Slots: 1}
		if raw, present := l["slots"]; present {
			n, isInt := raw.(int64)
			if !isInt || n < 1 || n > 64 {
				return nil, errorf("%s.slots must be a whole number from 1 to 64", where)
			}
			lane.Slots = int(n)
		}
		if raw, present := l["tasks"]; present {
			items, isList := raw.([]any)
			if !isList {
				return nil, errorf("%s.tasks must be a list of mise task names", where)
			}
			for _, item := range items {
				task, _ := item.(string)
				if strings.TrimSpace(task) == "" {
					return nil, errorf("%s.tasks must be a list of mise task names", where)
				}
				if other, taken := owner[task]; taken && other != name {
					return nil, errorf("task %q is in two lanes: %s and %s", task, other, name)
				}
				owner[task] = name
				lane.Tasks = append(lane.Tasks, task)
			}
		}
		jobs.Lanes[name] = lane
	}
	return jobs, nil
}

// parseResources reads [jobs.resources.*] and [jobs.tasks.*] into jobs.
func parseResources(t map[string]any, jobs *Jobs) error {
	if raw, ok := t["resources"]; ok {
		resources, isTable := raw.(map[string]any)
		if !isTable {
			return errorf("jobs.resources must be a table of resources, such as [jobs.resources.gradle]")
		}
		for name, value := range resources {
			where := "jobs.resources." + quoteKey(name)
			if !NamePattern.MatchString(name) {
				return errorf("%s: resource names must match %s", where, NamePattern)
			}
			r, err := table(value, where, "slots", "values")
			if err != nil {
				return err
			}
			res := Resource{}
			if raw, present := r["values"]; present {
				items, isList := raw.([]any)
				if !isList || len(items) == 0 {
					return errorf("%s.values must be a list of names, one per slot", where)
				}
				seen := map[string]bool{}
				for _, item := range items {
					v, _ := item.(string)
					if strings.TrimSpace(v) == "" || seen[v] {
						return errorf("%s.values must be a list of different non-empty names, one per slot", where)
					}
					seen[v] = true
					res.Values = append(res.Values, v)
				}
				res.Slots = len(res.Values)
			}
			if raw, present := r["slots"]; present {
				n, isInt := raw.(int64)
				if !isInt || n < 1 || n > 64 {
					return errorf("%s.slots must be a whole number from 1 to 64", where)
				}
				if res.Values != nil && int(n) != len(res.Values) {
					return errorf("%s: slots = %d but values names %d; leave slots out or make them agree", where, n, len(res.Values))
				}
				res.Slots = int(n)
			}
			if res.Slots == 0 {
				res.Slots = 1
			}
			jobs.Resources[name] = res
		}
	}
	raw, ok := t["tasks"]
	if !ok {
		return nil
	}
	tasks, isTable := raw.(map[string]any)
	if !isTable {
		return errorf("jobs.tasks must be a table of tasks, such as [jobs.tasks.android-ui]")
	}
	for name, value := range tasks {
		where := "jobs.tasks." + quoteKey(name)
		if strings.TrimSpace(name) == "" {
			return errorf("jobs.tasks: a task needs a name")
		}
		tt, err := table(value, where, "requires", "memory")
		if err != nil {
			return err
		}
		task := Task{}
		if text, err := optionalText(tt, "memory", where+".memory"); err != nil {
			return err
		} else if text != "" {
			if task.Memory, err = ParseSize(text); err != nil {
				return errorf("%s.memory: %v", where, err)
			}
		}
		if raw, present := tt["requires"]; present {
			items, isList := raw.([]any)
			if !isList {
				return errorf("%s.requires must be a list of resource names", where)
			}
			seen := map[string]bool{}
			for _, item := range items {
				r, _ := item.(string)
				if _, declared := jobs.Resources[r]; !declared {
					return errorf("%s.requires: %q is not declared in [jobs.resources]", where, r)
				}
				if seen[r] {
					return errorf("%s.requires names %q twice", where, r)
				}
				seen[r] = true
				task.Requires = append(task.Requires, r)
			}
		}
		jobs.Tasks[name] = task
	}
	return nil
}

// parseDocs reads [docs]: owners maps path patterns to the documents that describe them.
func parseDocs(value any) (DocOwners, error) {
	d, err := table(value, "docs", "owners")
	if err != nil {
		return nil, err
	}
	raw, ok := d["owners"]
	if !ok {
		return nil, nil
	}
	owners, isTable := raw.(map[string]any)
	if !isTable {
		return nil, errorf("docs.owners must be a table of \"path pattern\" = [\"document\", ...]")
	}
	out := DocOwners{}
	for pattern, list := range owners {
		where := "docs.owners." + quoteKey(pattern)
		if _, err := relative(pattern, where, true); err != nil {
			return nil, err
		}
		items, isList := list.([]any)
		if !isList || len(items) == 0 {
			return nil, errorf("%s must be a list of documents, such as [\"README.md\"]", where)
		}
		for _, item := range items {
			doc, err := relative(item, where, true)
			if err != nil {
				return nil, err
			}
			out[pattern] = append(out[pattern], doc)
		}
	}
	return out, nil
}

// parseShelf reads the document search table. where is its name in the file
// (integrations.shelf) so errors point at it.
func parseShelf(value any, where string) (*Shelf, error) {
	t, err := table(value, where, "engine", "autosync", "collections", "port", "embed_model", "smoke", "context")
	if err != nil {
		return nil, err
	}
	shelf := &Shelf{Collections: map[string]string{"docs": "docs"}, Patterns: map[string]string{"docs": DefaultPattern}}
	if raw, ok := t["engine"]; ok {
		engine, _ := raw.(string)
		if !contains(ShelfEngines, engine) {
			return nil, errorf("%s.engine must be one of: %s", where, strings.Join(ShelfEngines, ", "))
		}
		shelf.Engine = engine
	}
	if raw, ok := t["autosync"]; ok {
		on, isBool := raw.(bool)
		if !isBool {
			return nil, errorf("%s.autosync must be true or false", where)
		}
		shelf.AutoSyncOff = !on
	}
	if raw, ok := t["collections"]; ok {
		collections, isTable := raw.(map[string]any)
		if !isTable || len(collections) == 0 {
			return nil, errorf("%s.collections must map at least one name to a folder", where)
		}
		shelf.Collections, shelf.Patterns = map[string]string{}, map[string]string{}
		for key, value := range collections {
			if !collectionPattern.MatchString(key) {
				return nil, errorf("%s.collections: invalid collection name %q", where, key)
			}
			// Either a folder, or { path = folder, pattern = glob } to take only part of it.
			at := where + ".collections." + key
			folder, pattern := value, any(DefaultPattern)
			if entry, isTable := value.(map[string]any); isTable {
				if entry, err = table(entry, at, "path", "pattern"); err != nil {
					return nil, err
				}
				folder = entry["path"]
				if raw, ok := entry["pattern"]; ok {
					pattern = raw
				}
				at += ".path"
			}
			if shelf.Collections[key], err = relative(folder, at, true); err != nil {
				return nil, err
			}
			if shelf.Patterns[key], err = filePattern(pattern, where+".collections."+key+".pattern"); err != nil {
				return nil, err
			}
		}
	}
	if raw, ok := t["port"]; ok {
		port, isInt := raw.(int64)
		if !isInt || port < 1024 || port > 65535 {
			return nil, errorf("%s.port must be an integer between 1024 and 65535", where)
		}
		shelf.Port = int(port)
	}
	if shelf.EmbedModel, err = optionalText(t, "embed_model", where+".embed_model"); err != nil {
		return nil, err
	}
	if raw, ok := t["smoke"]; ok {
		s, err := table(raw, where+".smoke", "lex", "vec", "expect")
		if err != nil {
			return nil, err
		}
		smoke := &Smoke{}
		for key, target := range map[string]*string{"lex": &smoke.Lex, "vec": &smoke.Vec, "expect": &smoke.Expect} {
			if *target, err = requiredText(s[key], where+".smoke."+key); err != nil {
				return nil, err
			}
		}
		shelf.Smoke = smoke
	}
	if raw, ok := t["context"]; ok {
		entries, isTable := raw.(map[string]any)
		if !isTable {
			return nil, errorf("%s.context must map folders to one-line descriptions", where)
		}
		shelf.Context = map[string]string{}
		for key, value := range entries {
			at := where + ".context." + quoteKey(key)
			folder, err := relative(key, at, true)
			if err != nil {
				return nil, err
			}
			folder = path.Clean(folder)
			text, err := requiredText(value, at)
			if err != nil {
				return nil, err
			}
			// One line: the engine lists descriptions line by line, and takes a leading
			// dash for an option.
			if text = strings.TrimSpace(text); strings.ContainsAny(text, "\r\n") || strings.HasPrefix(text, "-") {
				return nil, errorf("%s must be one line of text that does not start with a dash", at)
			}
			if _, twice := shelf.Context[folder]; twice {
				return nil, errorf("%s names the folder %s a second time", at, folder)
			}
			shelf.Context[folder] = text
		}
		for folder := range shelf.Context {
			used := false
			for _, root := range shelf.Collections {
				_, inside := Within(root, folder)
				_, around := Within(folder, root)
				used = used || inside || around
			}
			if !used {
				return nil, errorf("%s.context.%s is not part of any collection: use a collection folder, or a path inside or around one", where, quoteKey(folder))
			}
		}
	}
	return shelf, nil
}

// Parse reads and validates orai.toml.
func Parse(data []byte) (*Config, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, errorf("orai.toml: %v", err)
	}
	return validate(raw)
}

// identity is what the local file may not set: these name the project's mailbox and
// index, and a checkout that changed them would silently stop seeing its own.
var identity = []string{"schema", "name", "session"}

// Overlay reads orai.toml with a local settings file applied over it. The shared file
// must be valid by itself, so a checkout without the local file always works. Then the
// local file's values are laid over it key by key: a table is merged into the shared
// table of the same name, and anything else replaces the shared value. The result is
// validated as a whole, exactly like a single file. Nothing can be removed this way,
// and a list (a lane's tasks) is replaced as a whole.
func Overlay(shared, local []byte) (*Config, error) {
	var base, over map[string]any
	if err := toml.Unmarshal(shared, &base); err != nil {
		return nil, errorf("orai.toml: %v", err)
	}
	if _, err := validate(base); err != nil {
		return nil, err
	}
	if err := toml.Unmarshal(local, &over); err != nil {
		return nil, errorf("%s: %v", LocalName, err)
	}
	for _, key := range identity {
		if _, set := over[key]; set {
			return nil, errorf("%s: `%s` belongs in orai.toml (the project's mailbox and index are named from it)", LocalName, key)
		}
	}
	if _, err := table(over, LocalName, "leader", "roles", "integrations", "jobs"); err != nil {
		return nil, err
	}
	var keys []string
	cfg, err := validate(overlay(base, over, "", &keys))
	if err != nil {
		return nil, errorf("%s, applied over orai.toml: %v", LocalName, err)
	}
	sort.Strings(keys)
	cfg.LocalKeys = keys
	return cfg, nil
}

// overlay returns base with over laid on top, and appends the dotted path of every
// setting over supplied to keys. Neither argument is modified.
func overlay(base, over map[string]any, prefix string, keys *[]string) map[string]any {
	merged := make(map[string]any, len(base)+len(over))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range over {
		mine, isTable := value.(map[string]any)
		theirs, wasTable := base[key].(map[string]any)
		if isTable && wasTable {
			merged[key] = overlay(theirs, mine, prefix+key+".", keys)
			continue
		}
		merged[key] = value
		*keys = append(*keys, prefix+key)
	}
	return merged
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
		if cfg.DocOwners, err = parseDocs(raw); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func Load(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	cfg, err := Parse(data)
	if err != nil {
		return nil, errorf("%s: %v", file, strings.TrimPrefix(err.Error(), "orai.toml: "))
	}
	return cfg, nil
}

// LoadWithLocal reads file and, when localFile exists, applies it over file (see
// Overlay). A missing local file is the normal case and changes nothing.
func LoadWithLocal(file, localFile string) (*Config, error) {
	cfg, err := Load(file)
	if err != nil {
		return nil, err
	}
	local, err := os.ReadFile(localFile)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	shared, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if cfg, err = Overlay(shared, local); err != nil {
		// The message names the file by its base name; point at the one that was read.
		return nil, errorf("%s", strings.Replace(err.Error(), LocalName, localFile, 1))
	}
	cfg.LocalFile = localFile
	return cfg, nil
}
