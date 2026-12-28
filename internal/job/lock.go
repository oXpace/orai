package job

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

func runLock(p *project.Project) string { return filepath.Join(Dir(p), "run.lock") }

// slotLock is slot i (0-based) of lane; the default lane's first is run.lock, as before
// lanes.
func slotLock(p *project.Project, lane string, i int) string {
	if lane == "" || (lane == config.DefaultLane && i == 0) {
		return runLock(p)
	}
	return filepath.Join(Dir(p), "slots", fmt.Sprintf("%s-%d.lock", lane, i+1))
}

// worktreeLock keeps a lane of several slots to one job per worktree.
func worktreeLock(p *project.Project, lane, worktree string) string {
	sum := sha256.Sum256([]byte(worktree))
	return filepath.Join(Dir(p), "slots", lane+"-wt-"+hex.EncodeToString(sum[:6])+".lock")
}

func aliveLock(p *project.Project, id string) string {
	return filepath.Join(recordDir(p, id), "alive.lock")
}

// openLock opens path for flock without taking it. Go opens files close-on-exec, so a
// child gets the lock only through ExtraFiles.
func openLock(path string) (*os.File, error) {
	if err := state.PrivateDirs(filepath.Dir(path)); err != nil {
		return nil, err
	}
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
}

func tryLock(f *os.File) (bool, error) {
	err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return false, nil
	}
	return err == nil, err
}

// held reports whether some process holds the lock at path.
func held(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	// Shared, so two readers probing at once do not see each other as the holder.
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return true
	}
	if err == nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	}
	return false
}

// judgeHolder reads who holds the slot and whether waiting on it is legitimate: its
// Orai is alive, or its run deadline has not passed (D7).
func judgeHolder(p *project.Project, path string) (id string, legit bool, note string) {
	data, _ := os.ReadFile(path)
	id = strings.TrimSpace(string(data))
	if !idPattern.MatchString(id) {
		return "", false, "an unknown process holds the job slot"
	}
	r, err := Load(p, id)
	if err != nil {
		return id, false, "job " + id + " (no record)"
	}
	note = fmt.Sprintf("job %s (%s", id, r.Task)
	if r.Role != "" {
		note += ", " + r.Role
	}
	if r.DeadlineAt != "" {
		note += ", runs until " + r.DeadlineAt
	}
	note += ")"
	if Terminal(r.Status) {
		return id, false, note + " ended but something it started still holds the slot"
	}
	if held(aliveLock(p, id)) {
		return id, true, note
	}
	deadline, err := time.Parse(time.RFC3339, r.DeadlineAt)
	return id, err == nil && Now().Before(deadline), note + " lost its Orai process"
}

// SlotPath is the slot file a job ran in ("" if it never took one).
func SlotPath(p *project.Project, r *Record) string {
	switch {
	case r.Slot > 0:
		return slotLock(p, r.Lane, r.Slot-1)
	case r.Status != Waiting && r.Lane == "":
		return runLock(p) // recorded before lanes
	}
	return ""
}

// SlotPaths are the slot files a job ran in: its lane's and its resources'.
func SlotPaths(p *project.Project, r *Record) []string {
	var paths []string
	if path := SlotPath(p, r); path != "" {
		paths = append(paths, path)
	}
	for _, res := range r.Resources {
		paths = append(paths, resourceLock(p, res.Name, res.Slot-1))
	}
	return paths
}

// HeldSlot is the first slot file of r that still names r and is held ("" if none).
func HeldSlot(p *project.Project, r *Record) string {
	for _, path := range SlotPaths(p, r) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) == r.ID && held(path) {
			return path
		}
	}
	return ""
}

// heldInName reports whether a slot of r still names r and is held by something other
// than the Orai of a job under way.
func heldInName(p *project.Project, r *Record) bool {
	names := func(path string) bool {
		data, err := os.ReadFile(path)
		return err == nil && strings.TrimSpace(string(data)) == r.ID
	}
	for _, path := range SlotPaths(p, r) {
		// Named again after the look: the next job may have taken the slot and started
		// its task meanwhile, and the holder found is that task.
		if names(path) && heldByOthers(p, path) && names(path) {
			return true
		}
	}
	return false
}
