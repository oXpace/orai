package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/project"
)

// Load reads one record. The ID must look like one, so it cannot leave .orai/jobs.
func Load(p *project.Project, id string) (*Record, error) {
	if !idPattern.MatchString(id) {
		return nil, &UsageError{fmt.Sprintf("not a job ID: %q", id)}
	}
	data, err := os.ReadFile(filepath.Join(recordDir(p, id), "job.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("no job %s", id)
	}
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("job %s: %v", id, err)
	}
	if r.StartedAt == "" {
		// 0.13.0 wrote the start time as "onStartat".
		var old struct {
			StartedAt string `json:"onStartat"`
		}
		if json.Unmarshal(data, &old) == nil {
			r.StartedAt = old.StartedAt
		}
	}
	return &r, nil
}

// View is a record as read now: a job whose Orai died shows as interrupted (the file is
// not changed), Current says whether its worktree still holds the same code, and
// LockHeld whether the slot is still taken in its name.
type View struct {
	Record
	Current  *bool `json:"current"`
	LockHeld bool  `json:"lock_held"`
	// Detached is what the task started with `orai job detach`, and whether it lives.
	Detached []Detached `json:"detached,omitempty"`
}

// snapshots computes each worktree's current code once per listing.
type snapshots map[string]*Source

func (s snapshots) of(dir string) *Source {
	if src, ok := s[dir]; ok {
		return src
	}
	src, err := Snapshot(dir)
	if err != nil {
		src = nil
	}
	s[dir] = src
	return src
}

func view(p *project.Project, r *Record, now snapshots) View {
	v := View{Record: *r}
	if !Terminal(r.Status) && !held(aliveLock(p, r.ID)) {
		// It may have ended between the two looks: read it once more.
		if again, err := Load(p, r.ID); err == nil {
			r, v.Record = again, *again
		}
		if !Terminal(r.Status) {
			v.Status = Interrupted
		}
	}
	for _, path := range SlotPaths(p, r) {
		if data, err := os.ReadFile(path); err == nil && strings.TrimSpace(string(data)) == r.ID && held(path) {
			v.LockHeld = true
		}
	}
	v.Detached, _ = loadDetached(p, r.ID)
	for i := range v.Detached {
		live := alive(v.Detached[i].PID)
		v.Detached[i].Alive = &live
	}
	if r.Source != nil {
		if current := now.of(r.Cwd); current != nil {
			same := *current == *r.Source
			v.Current = &same
		}
	}
	return v
}

// Show returns one job as read now.
func Show(p *project.Project, id string) (View, error) {
	r, err := Load(p, id)
	if err != nil {
		return View{}, err
	}
	return view(p, r, snapshots{}), nil
}

// List returns every recorded job, oldest first.
func List(p *project.Project) ([]View, error) {
	entries, err := os.ReadDir(Dir(p))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() && idPattern.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	views, now := []View{}, snapshots{}
	for _, id := range ids {
		r, err := Load(p, id)
		if err != nil {
			if _, statErr := os.Stat(filepath.Join(recordDir(p, id), "job.json")); errors.Is(statErr, fs.ErrNotExist) {
				continue // a job still writing its first record
			}
			// Records are written whole (rename), so this one is damaged: shown, not
			// taken for no job.
			views = append(views, View{Record: Record{ID: id, Status: Error, Error: "unreadable record: " + err.Error()}})
			continue
		}
		views = append(views, view(p, r, now))
	}
	return views, nil
}

// Damaged is a job record that could not be read.
type Damaged struct {
	ID  string
	Err error
}

// Recent returns the records of the jobs under way and of those written since then,
// oldest first, without comparing code as List does. A job whose Orai died shows as
// interrupted.
func Recent(p *project.Project, since time.Time) ([]Record, []Damaged, error) {
	entries, err := os.ReadDir(Dir(p)) // sorted by name, so by time
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	var records []Record
	var damaged []Damaged
	for _, e := range entries {
		id := e.Name()
		if !e.IsDir() || !idPattern.MatchString(id) {
			continue
		}
		info, err := os.Stat(filepath.Join(recordDir(p, id), "job.json"))
		if errors.Is(err, fs.ErrNotExist) {
			continue // a job still writing its first record
		}
		if err == nil && info.ModTime().Before(since) && !held(aliveLock(p, id)) {
			continue
		}
		r, err := Load(p, id)
		if err != nil {
			damaged = append(damaged, Damaged{id, err})
			continue
		}
		if !Terminal(r.Status) && !held(aliveLock(p, id)) {
			// It may have ended between the two looks: read it once more.
			if again, err := Load(p, id); err == nil {
				r = again
			}
			if !Terminal(r.Status) {
				r.Status = Interrupted
			}
		}
		records = append(records, *r)
	}
	return records, damaged, nil
}

// Short prints a duration the way it is typed: 60m, 90s, 1h30m.
func Short(d time.Duration) string {
	text := d.String()
	for _, zero := range []string{"m0s", "h0m"} {
		if strings.HasSuffix(text, zero) {
			text = strings.TrimSuffix(text, zero[1:])
		}
	}
	return text
}
