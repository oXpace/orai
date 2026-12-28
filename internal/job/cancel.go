package job

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/project"
)

func cancelMark(p *project.Project, id string) string {
	return filepath.Join(recordDir(p, id), "cancel")
}

func cancelled(p *project.Project, id string) bool {
	_, err := os.Stat(cancelMark(p, id))
	return err == nil
}

// Cancel ends a waiting or running job: it leaves a mark the job's Orai acts on within
// a poll, and waits for the job to end. A job whose Orai is gone but whose task still
// holds its slot has its process group ended directly.
func Cancel(p *project.Project, id string, out io.Writer) (View, error) {
	r, err := Load(p, id)
	if err != nil {
		return View{}, err
	}
	if v := view(p, r, snapshots{}); Terminal(v.Status) && !v.LockHeld {
		return v, &UsageError{fmt.Sprintf("job %s already ended (%s)", id, v.Status)}
	}
	if err := os.WriteFile(cancelMark(p, id), []byte(stamp(Now())+"\n"), 0o600); err != nil {
		return View{}, err
	}
	limit := Now().Add(KillGrace + 5*Poll)
	for held(aliveLock(p, id)) && Now().Before(limit) {
		time.Sleep(Poll)
	}
	if r, err = Load(p, id); err != nil {
		return View{}, err
	}
	paths := SlotPaths(p, r)
	// stuck reads the job again and keeps LockHeld only while something other than a
	// waiting job's Orai holds a slot in its name.
	stuck := func() View {
		v := view(p, r, snapshots{})
		v.LockHeld = v.LockHeld && heldInName(p, r)
		return v
	}
	holdersOf := func() []int {
		var groups []int
		for _, path := range paths {
			found, err := holders(p, path)
			if err != nil {
				fmt.Fprintf(out, "warning: cannot tell which processes hold the slot (%v); only the recorded process group is ended\n", err)
			}
			groups = append(groups, found...)
		}
		return groups
	}
	v := stuck()
	if v.LockHeld && !held(aliveLock(p, id)) {
		groups := holdersOf()
		if r.PGID > 0 {
			groups = append(groups, r.PGID)
		}
		fmt.Fprintf(out, "job %s has no Orai process; ending what still holds its slot (process groups %v)\n", id, groups)
		signal := func(sig syscall.Signal) {
			for _, g := range groups {
				_ = syscall.Kill(-g, sig)
			}
		}
		signal(syscall.SIGTERM)
		for wait := Now().Add(KillGrace); v.LockHeld && Now().Before(wait); v = stuck() {
			time.Sleep(Poll)
		}
		if v.LockHeld {
			groups = append(groups, holdersOf()...)
			signal(syscall.SIGKILL)
			// Killed processes let go of the slot when the system gets to them.
			for wait := Now().Add(KillGrace); v.LockHeld && Now().Before(wait); v = stuck() {
				time.Sleep(Poll)
			}
		}
	}
	if r.Status == Running || r.Status == Waiting {
		r.Status, r.EndedAt = Cancelled, stamp(Now())
		r.Error = "cancelled after its Orai process was gone"
		if err := write(p, r); err != nil {
			return v, err
		}
		v = stuck()
	}
	return v, nil
}
