package job

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// Wait reasons, as the record's waiting_reason names them while a job waits.
const (
	WaitLane     = "lane"     // every slot of its lane is taken
	WaitWorktree = "worktree" // its lane has several slots and runs one job per worktree
	WaitResource = "resource" // a resource it requires is taken
	WaitYield    = "yield"    // an older job that has waited long requires that resource
	WaitStale    = "stale"    // what holds the slot is no live job; given up after StaleGrace
	WaitBudget   = "budget"   // the memory the running jobs reserved leaves too little
	WaitPressure = "pressure" // the system reports memory pressure
)

// PausePressure is the system memory pressure level from which jobs that declare memory
// wait (macOS's warn; see systemPressure). Below critical, one runs alone: the pause is
// there to keep jobs from piling up, and a long warning would hold back a single build.
const (
	PausePressure    = 2
	CriticalPressure = 4
)

// MemoryPressure reads the system memory pressure: 1 normal, 2 warn, 4 critical; ok is
// false where it cannot be read. Tests replace it.
var MemoryPressure = systemPressure

// WaitingOn is what a waiting job waits for: the lane or resource, and the job and
// process that hold it (or, when it yields, the older job it yields to).
type WaitingOn struct {
	Lane     string `json:"lane,omitempty"`
	Resource string `json:"resource,omitempty"`
	Job      string `json:"job,omitempty"`
	PID      int    `json:"pid,omitempty"`
	Command  string `json:"command,omitempty"`
	// Detail is the memory sums for budget, the pressure level and the sums for pressure, and else why
	// the holding process is not known.
	Detail string `json:"detail,omitempty"`
}

// HeldResource is a resource slot a job took: 1-based, and the slot's value if the
// resource names its slots.
type HeldResource struct {
	Name  string `json:"name"`
	Slot  int    `json:"slot"`
	Value string `json:"value,omitempty"`
}

func admitLock(p *project.Project) string { return filepath.Join(Dir(p), "admit.lock") }

// resourceLock is slot i (0-based) of a resource; resources have a folder of their own
// so a resource never shares a file with a lane of the same name.
func resourceLock(p *project.Project, name string, i int) string {
	return filepath.Join(Dir(p), "resources", fmt.Sprintf("%s-%d.lock", name, i+1))
}

func runningMark(p *project.Project, id string) string {
	return filepath.Join(Dir(p), "running", id)
}

// memoryInUse is the memory reserved by the running jobs other than id whose Orai is
// alive, from their running marks (bytes in each).
func memoryInUse(p *project.Project, id string) int64 {
	entries, _ := os.ReadDir(filepath.Join(Dir(p), "running"))
	var sum int64
	for _, e := range entries {
		other := e.Name()
		if other == id || !idPattern.MatchString(other) || !held(aliveLock(p, other)) {
			continue
		}
		data, _ := os.ReadFile(runningMark(p, other))
		var n int64
		if _, err := fmt.Sscan(strings.TrimSpace(string(data)), &n); err == nil && n > 0 {
			sum += n
		}
	}
	return sum
}

// Size prints bytes as orai.toml takes them: 8GiB, 1.5GiB, 512MiB.
func Size(n int64) string {
	for _, u := range []struct {
		name string
		size int64
	}{{"TiB", 1 << 40}, {"GiB", 1 << 30}, {"MiB", 1 << 20}, {"KiB", 1 << 10}} {
		if n >= u.size {
			text := strconv.FormatFloat(float64(n)/float64(u.size), 'f', 1, 64)
			return strings.TrimSuffix(text, ".0") + u.name
		}
	}
	return fmt.Sprintf("%dB", n)
}

func waitingMark(p *project.Project, id string) string {
	return filepath.Join(Dir(p), "waiting", id)
}

// ResourceEnv is the variable a task reads the value of the resource slot it took from:
// ORAI_RESOURCE_ and the name in capitals, - as _.
func ResourceEnv(name string) string {
	return "ORAI_RESOURCE_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
}

// group is a set of slot files of which a job takes one: a lane's, a resource's, or the
// one worktree lock of a lane with several slots.
type group struct {
	kind, name string
	paths      []string
	files      []*os.File
	values     []string
	taken      int
}

func openGroup(kind, name string, paths, values []string) (*group, error) {
	g := &group{kind: kind, name: name, paths: paths, values: values, taken: -1}
	for _, path := range paths {
		f, err := openLock(path)
		if err != nil {
			g.close()
			return nil, err
		}
		g.files = append(g.files, f)
	}
	return g, nil
}

func (g *group) try() (bool, error) {
	for i, f := range g.files {
		ok, err := tryLock(f)
		if err != nil {
			return false, err
		}
		if ok {
			g.taken = i
			return true, nil
		}
	}
	return false, nil
}

func (g *group) release() {
	if g.taken >= 0 {
		_ = syscall.Flock(int(g.files[g.taken].Fd()), syscall.LOCK_UN)
		g.taken = -1
	}
}

// keep closes the files of the slots not taken.
func (g *group) keep() *os.File {
	var kept *os.File
	for i, f := range g.files {
		if i == g.taken {
			kept = f
		} else {
			f.Close()
		}
	}
	g.files = []*os.File{kept}
	g.paths = []string{g.paths[g.taken]}
	g.taken = 0
	return kept
}

// close closes every file; closing (not unlocking) leaves a lock with a child that
// inherited it.
func (g *group) close() {
	for _, f := range g.files {
		f.Close()
	}
}

type blocker struct {
	reason, name string
	group        *group
	olderJob     string // the job yielded to
	detail       string // budget and pressure
}

// attempt takes one slot of every group, or none: it lets go of what it took when one
// is taken. Before resources it yields to older jobs that have waited YieldAfter and
// require one of them. Called under the admission lock.
func attempt(p *project.Project, r *Record, groups []*group) (*blocker, error) {
	if len(r.Requires) > 0 {
		if name, older := reserved(p, r); name != "" {
			return &blocker{reason: WaitYield, name: name, olderJob: older}, nil
		}
	}
	for i, g := range groups {
		ok, err := g.try()
		if err != nil || !ok {
			for _, done := range groups[:i] {
				done.release()
			}
			if err != nil {
				return nil, err
			}
			reason := map[string]string{"lane": WaitLane, "resource": WaitResource, "worktree": WaitWorktree}[g.kind]
			return &blocker{reason: reason, name: g.name, group: g}, nil
		}
	}
	// Memory last: with every slot taken, so the sum is judged only for a job that could
	// start now. A job declaring no memory is not held back.
	if r.Memory > 0 && groups[0].kind != "worktree" {
		var b *blocker
		budget := p.Config.Jobs.Limits()
		if used := memoryInUse(p, r.ID); budget.Memory > 0 && used+r.Memory > budget.Memory {
			b = &blocker{reason: WaitBudget, detail: fmt.Sprintf("%s asked, %s of %s reserved by running jobs",
				Size(r.Memory), Size(used), Size(budget.Memory))}
		} else if level, ok := MemoryPressure(); budget.PauseOnPressure && ok &&
			(level >= CriticalPressure || level >= PausePressure && used > 0) {
			b = &blocker{reason: WaitPressure, detail: pressureDetail(level, r.Memory, used, budget.Memory)}
		}
		if b != nil {
			for _, g := range groups {
				g.release()
			}
			return b, nil
		}
	}
	return nil, nil
}

// pressureDetail says at which level a job waits, and what is asked and reserved.
func pressureDetail(level int, asked, used, budget int64) string {
	name := "warn"
	if level >= CriticalPressure {
		name = "critical"
	}
	detail := fmt.Sprintf("system memory pressure %s (level %d), %s asked, ", name, level, Size(asked))
	if budget > 0 {
		return detail + fmt.Sprintf("%s of %s reserved by running jobs", Size(used), Size(budget))
	}
	return detail + fmt.Sprintf("%s reserved by running jobs, no budget set", Size(used))
}

// reserved names a resource r requires that an older waiting job has required for
// YieldAfter or longer (Slurm's reservation for its top job, without run times), and
// that job, while that job waits on a resource. The oldest such job yields to none, so
// they do not wait on each other.
func reserved(p *project.Project, r *Record) (string, string) {
	entries, err := os.ReadDir(filepath.Join(Dir(p), "waiting"))
	if err != nil {
		return "", ""
	}
	mine := map[string]bool{}
	for _, name := range r.Requires {
		mine[name] = true
	}
	limit := Now().Add(-p.Config.Jobs.Yield())
	var ids []string
	for _, e := range entries {
		ids = append(ids, e.Name())
	}
	sort.Strings(ids)
	for _, id := range ids {
		if id == r.ID || !idPattern.MatchString(id) {
			continue
		}
		other, err := Load(p, id)
		// Only a job contending for resources holds them back: one waiting on its lane,
		// the budget or memory pressure would leave them idle.
		if err != nil || other.Status != Waiting || (other.WaitingReason != WaitResource && other.WaitingReason != WaitYield) ||
			!held(aliveLock(p, id)) {
			continue
		}
		created, err := time.Parse(time.RFC3339, other.CreatedAt)
		if err != nil || created.After(limit) || !older(other, r) {
			continue
		}
		for _, name := range other.Requires {
			if mine[name] {
				return name, id
			}
		}
	}
	return "", ""
}

func older(a, b *Record) bool {
	if a.CreatedAt != b.CreatedAt {
		return a.CreatedAt < b.CreatedAt
	}
	return a.ID < b.ID
}

// waitAll takes one slot of every group, all or none, and returns "" once it has them
// (admitted has run under the admission lock), or the status that ended the wait
// (wait_timeout, interrupted, cancelled). A wait ends as abandoned only when no holder
// is a live job for StaleGrace. It records why it waits whenever that changes.
func waitAll(p *project.Project, r *Record, groups []*group, limit time.Duration, signals <-chan os.Signal, out io.Writer, admitted func() error) (string, error) {
	admit, err := openLock(admitLock(p))
	if err != nil {
		return "", err
	}
	defer admit.Close()
	if len(r.Requires) > 0 {
		mark := waitingMark(p, r.ID)
		if err := openLockDir(mark); err == nil {
			_ = os.WriteFile(mark, nil, 0o600)
			defer os.Remove(mark)
		}
	}
	begin := Now()
	shown, staleKey := "", ""
	var staleSince time.Time
	var holderOf map[string]WaitingOn // lsof results by holder, read once per holder
	for {
		if err := syscall.Flock(int(admit.Fd()), syscall.LOCK_EX); err != nil {
			return "", err
		}
		b, err := attempt(p, r, groups)
		if err != nil {
			_ = syscall.Flock(int(admit.Fd()), syscall.LOCK_UN)
			return "", err
		}
		if b == nil {
			status := ""
			if cancelled(p, r.ID) {
				status = Cancelled
				fmt.Fprintln(out, "cancelled while waiting")
			} else if limit > 0 && Now().Sub(begin) >= limit {
				status = WaitTimeout
				fmt.Fprintf(out, "gave up after waiting %s (--wait-timeout)\n", limit)
			}
			if status == "" && admitted != nil {
				err = admitted()
			}
			if status != "" || err != nil {
				for _, g := range groups {
					g.release()
				}
			}
			_ = syscall.Flock(int(admit.Fd()), syscall.LOCK_UN)
			return status, err
		}
		on, legit, note, path, holder := judgeBlocker(p, b)
		_ = syscall.Flock(int(admit.Fd()), syscall.LOCK_UN)

		reason := b.reason
		if !legit {
			reason = WaitStale
		}
		key := reason + "\x00" + b.name + "\x00" + holder + "\x00" + b.detail
		if key != shown {
			shown = key
			if holderOf == nil {
				holderOf = map[string]WaitingOn{}
			}
			// The reason first: other jobs judge yielding by it, and lsof may be slow.
			r.WaitingReason, r.WaitingOn = reason, &on
			_ = write(p, r)
			if holder != "" && path != "" && b.olderJob == "" {
				if known, seen := holderOf[path+holder]; seen {
					on.PID, on.Command, on.Detail = known.PID, known.Command, known.Detail
				} else {
					var err error
					if on.PID, on.Command, err = holdingProcess(p, path); err != nil {
						on.Detail = "holding process not fully known: " + err.Error()
					}
					holderOf[path+holder] = on
				}
				r.WaitingOn = &on
				_ = write(p, r)
			}
			fmt.Fprintf(out, "waiting: %s\n", note)
			if !legit && path != "" {
				fmt.Fprintf(out, "  %s\n", SlotAdvice(p, path, holder))
			}
		}
		now := Now()
		if legit {
			staleSince, staleKey = time.Time{}, ""
		} else if staleKey != key {
			staleSince, staleKey = now, key
		} else if now.Sub(staleSince) >= StaleGrace {
			fmt.Fprintf(out, "the job slot is held without a running job (%s); %s\n", note, SlotAdvice(p, path, holder))
			return WaitTimeout, nil
		}
		if cancelled(p, r.ID) {
			fmt.Fprintln(out, "cancelled while waiting")
			return Cancelled, nil
		}
		if limit > 0 && now.Sub(begin) >= limit {
			fmt.Fprintf(out, "gave up after waiting %s (--wait-timeout)\n", limit)
			return WaitTimeout, nil
		}
		select {
		case <-signals:
			return Interrupted, nil
		case <-time.After(Poll):
		}
	}
}

func openLockDir(path string) error { return os.MkdirAll(filepath.Dir(path), 0o700) }

// judgeBlocker says what the wait is on, whether it is legitimate (a live job holds it,
// or it yields), the line to show, and the slot file and job ID of the holder judged.
func judgeBlocker(p *project.Project, b *blocker) (on WaitingOn, legit bool, note, path, holder string) {
	switch b.reason {
	case WaitYield:
		on = WaitingOn{Resource: b.name, Job: b.olderJob}
		return on, true, fmt.Sprintf("resource %s is kept for job %s, which has waited longer", b.name, b.olderJob), "", b.olderJob
	case WaitWorktree:
		return WaitingOn{Lane: b.name}, true, "another job of this lane in this worktree", "", ""
	case WaitBudget:
		return WaitingOn{Detail: b.detail}, true, "memory budget: " + b.detail, "", ""
	case WaitPressure:
		return WaitingOn{Detail: b.detail}, true, b.detail, "", ""
	}
	for i, slotPath := range b.group.paths {
		h, l, n := judgeHolder(p, slotPath)
		if i == 0 || (l && !legit) {
			holder, legit, note, path = h, l, n, slotPath
		}
	}
	if b.reason == WaitResource {
		on.Resource = b.name
		note = "resource " + b.name + ": " + note
	} else {
		on.Lane = b.name
	}
	on.Job = holder
	return on, legit, note, path, holder
}

// holdingProcess is the process holding the slot at path that is not the Orai of a job
// under way: the newest one, most likely the task's own worker rather than mise.
func holdingProcess(p *project.Project, path string) (int, string, error) {
	pids, _, err := others(p, path)
	if err != nil || len(pids) == 0 {
		return 0, "", err
	}
	sort.Ints(pids)
	pid := pids[len(pids)-1]
	names, err := commands([]int{pid})
	return pid, names[pid], err
}
