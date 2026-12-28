package job

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/oXpace/orai/internal/project"
)

// look adds root and its descendants as they are now to seen (pid → process group).
func look(seen map[int]int, root int) error {
	table, err := processes()
	if err != nil {
		return err
	}
	under := map[int]bool{root: true}
	for changed := true; changed; {
		changed = false
		for pid, pp := range table {
			if !under[pid] && under[pp[0]] {
				under[pid], changed = true, true
			}
		}
	}
	for pid := range under {
		if pp, ok := table[pid]; ok && pp[1] > 1 {
			seen[pid] = pp[1]
		}
	}
	return nil
}

// processes lists every process as pid → (ppid, pgid); tests replace it.
var processes = func() (map[int][2]int, error) {
	out, err := exec.Command("ps", "-A", "-o", "pid=,ppid=,pgid=").Output()
	if err != nil {
		return nil, toolError("ps", err)
	}
	table := map[int][2]int{}
	for _, line := range strings.Split(string(out), "\n") {
		var pid, ppid, pgid int
		if n, _ := fmt.Sscan(line, &pid, &ppid, &pgid); n == 3 {
			table[pid] = [2]int{ppid, pgid}
		}
	}
	return table, nil
}

// toolError names the tool that failed, with what it said.
func toolError(tool string, err error) error {
	var exit *exec.ExitError
	if errors.As(err, &exit) && len(exit.Stderr) > 0 {
		return fmt.Errorf("%s: %w: %s", tool, err, strings.TrimSpace(string(exit.Stderr)))
	}
	return fmt.Errorf("%s: %w", tool, err)
}

// foundNone reports whether err is how ps and lsof say that nothing matched: exit 1
// without a word.
func foundNone(out []byte, err error) bool {
	var exit *exec.ExitError
	return errors.As(err, &exit) && exit.ExitCode() == 1 && len(bytes.TrimSpace(out)) == 0 && len(exit.Stderr) == 0
}

// descendantGroups is the process groups of root's descendants other than its own.
func descendantGroups(root int) ([]int, error) {
	table, err := processes()
	if err != nil {
		return nil, err
	}
	under := map[int]bool{root: true}
	for changed := true; changed; {
		changed = false
		for pid, pp := range table {
			if !under[pid] && under[pp[0]] {
				under[pid], changed = true, true
			}
		}
	}
	seen := map[int]bool{}
	var groups []int
	for pid := range under {
		if g := table[pid][1]; pid != root && g > 1 && g != root && !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups, nil
}

// lsofHolders lists the pids that have path open (lsof -t). It fails when lsof could not
// say: it is missing or failed with output of its own.
var lsofHolders = func(path string) (pids []int, err error) {
	out, err := exec.Command("lsof", "-t", path).Output()
	if err != nil && !foundNone(out, err) {
		return nil, toolError("lsof", err)
	}
	for _, field := range strings.Fields(string(out)) {
		var pid int
		if _, err := fmt.Sscan(field, &pid); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}

// others is the pids holding path that are not the Orai of a job under way (or in its
// group): those open the slot only to wait on it.
func others(p *project.Project, path string) (pids []int, table map[int][2]int, err error) {
	all, err := lsofHolders(path)
	if err != nil {
		return nil, nil, err
	}
	if table, err = processes(); err != nil {
		return nil, nil, err
	}
	skip := oraiPIDs(p)
	for pid := range skip {
		if g := table[pid][1]; g > 1 {
			skip[-g] = true
		}
	}
	for _, pid := range all {
		if !skip[pid] && !skip[-table[pid][1]] {
			pids = append(pids, pid)
		}
	}
	return pids, table, nil
}

// holders is the process groups of what holds the lock at path, by lsof where there is
// one: a job's task outlives its Orai and mise, and only the slot it inherited leads
// to it. The Orai of a job under way and its group are left alone: it opens the slot
// only to wait on it.
func holders(p *project.Project, path string) ([]int, error) {
	pids, table, err := others(p, path)
	seen := map[int]bool{}
	var groups []int
	for _, pid := range pids {
		if g := table[pid][1]; g > 1 && !seen[g] {
			seen[g] = true
			groups = append(groups, g)
		}
	}
	return groups, err
}

// heldByOthers reports whether the slot at path is held by something other than the Orai
// of a job under way. A waiting job takes the slot the moment its holder lets go and
// writes its own ID only after, so "locked and still naming the old job" alone does not
// mean the old job holds it. When lsof or ps cannot say, the lock alone decides.
func heldByOthers(p *project.Project, path string) bool {
	if !held(path) {
		return false
	}
	pids, _, err := others(p, path)
	return err != nil || len(pids) > 0
}
