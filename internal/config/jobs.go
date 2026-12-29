package config

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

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
