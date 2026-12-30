package shelf

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// autoSyncDebounce is how long the documents must stay quiet before a sync: a burst of
// saves becomes one sync. AutoSync also looks over the documents this often. Tests
// shorten it.
var autoSyncDebounce = 3 * time.Second

// autoSyncRun is the sync AutoSync performs; tests replace it so no qmd runs.
var autoSyncRun = func(s *Settings, out io.Writer) error { return lifecycle(s, "sync", out) }

// AutoSync keeps the shelf index in step with the documents while a role session runs,
// so nobody has to remember `orai shelf sync` after editing a document. It looks over
// the declared collections every autoSyncDebounce and, once the documents have stayed
// the same for that long, runs the same sync as `orai shelf sync` (which also starts
// the server if it is down). A sync left over from while no session ran is caught up
// when it starts looking.
//
// It looks instead of watching: a kqueue watch (macOS) holds a file handle for every
// file in a watched folder, and in a large repository that filled the system's file
// table (issues 36, 42-46). A look holds no handle once it returns and lists only what
// QMD would index and git does not ignore (see documentStamps).
//
// Only one role host per project looks (issue 44): the one holding the autosync lock.
// The others try for it every period, so one takes over when that host ends. Each
// period also reads `autosync` again from orai.toml and orai.local.toml, so turning it
// off or on applies to running sessions without restarting them (issue 47).
//
// It never builds a shelf that was not built (`orai shelf init` stays a user step),
// writes nothing to the terminal (the provider owns it; output goes to
// .orai/shelf/autosync.log), and gives way when another orai shelf command holds the
// shelf lock, trying again later. The sync marker lets it skip what another role's
// sync already did.
func AutoSync(ctx context.Context, p *project.Project, role string) {
	if !UsesQMD(p) {
		return
	}
	if _, err := lookPath("qmd"); err != nil {
		return
	}
	s := NewSettings(p)
	if !exists(s.DB) || !exists(s.ConfigFile) {
		return
	}
	log, err := os.OpenFile(filepath.Join(s.Directory, "autosync.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer log.Close()
	s.Log = log

	var look *os.File // the autosync lock while this host is the one that looks
	defer func() {
		if look != nil {
			look.Close()
		}
	}()
	var changed time.Time         // last change seen that no sync has covered yet
	var seen map[string]time.Time // the documents as of the last look
	usedGit := map[string]bool{}  // collections git has listed once
	ticker := time.NewTicker(autoSyncDebounce)
	defer ticker.Stop()
	for first := true; ; first = false {
		if !first {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
		if !autoSyncOn(p) {
			if look != nil {
				look.Close()
				look = nil
				fmt.Fprintf(log, "%s %s: autosync = false; stopped looking\n", stamp(), role)
			}
			continue
		}
		if look == nil {
			if look = takeLook(s, role); look == nil {
				continue // another role's host looks
			}
			// Starting to look: catch up with what changed since the last sync.
			fmt.Fprintf(log, "%s %s: looking over the documents\n", stamp(), role)
			seen, _ = s.documentStamps(usedGit)
			changed = time.Time{}
			marker, err := os.Stat(s.SyncedFile())
			if err != nil {
				marker, err = os.Stat(s.DB) // an index built before markers existed
			}
			for _, modified := range seen {
				if err == nil && modified.After(marker.ModTime()) {
					changed = time.Now()
					break
				}
			}
			continue
		}
		autoSyncLooked(role)
		now, ok := s.documentStamps(usedGit)
		if !ok {
			fmt.Fprintf(log, "%s git ls-files failed; skipped this look\n", stamp())
			continue
		}
		if !maps.Equal(now, seen) {
			seen, changed = now, time.Now()
			continue // wait for the documents to stay quiet
		}
		if changed.IsZero() { // unchanged for a whole period: quiet long enough
			continue
		}
		if synced, err := os.Stat(s.SyncedFile()); err == nil && synced.ModTime().After(changed) {
			changed = time.Time{} // another sync already covered it
			continue
		}
		fmt.Fprintf(log, "%s sync\n", stamp())
		if err := autoSyncRun(s, log); err != nil {
			fmt.Fprintf(log, "%s sync failed (will retry on the next change): %v\n", stamp(), err)
			if !strings.Contains(err.Error(), "Another orai shelf command") {
				changed = time.Time{}
			} // else someone else is syncing: the next look tries again
			continue
		}
		changed = time.Time{}
	}
}

// autoSyncLooked is called on every look the host holding the lock makes; tests count
// them.
var autoSyncLooked = func(role string) {}

// autoSyncOn reads `autosync` as orai.toml and orai.local.toml say it now. If they
// cannot be read (a file mid-edit), it stays on.
func autoSyncOn(p *project.Project) bool {
	current, err := project.Load(p.Root)
	if err != nil || current.Config.Shelf == nil {
		return true
	}
	return !current.Config.Shelf.AutoSyncOff
}

// lookLock is the lock the looking host holds, with its role and process written in.
func lookLock(s *Settings) string { return filepath.Join(s.Directory, "autosync.lock") }

// takeLook takes the autosync lock without waiting and writes who holds it. It returns
// nil when another host holds it.
func takeLook(s *Settings, role string) *os.File {
	f, err := os.OpenFile(lookLock(s), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil
	}
	_ = f.Truncate(0)
	_, _ = f.WriteAt([]byte(fmt.Sprintf("%s pid %d\n", role, os.Getpid())), 0)
	return f
}

// AutoSyncHolder is who looks over the documents for the project ("staff pid 123"),
// or "" when no host does.
func AutoSyncHolder(p *project.Project) string {
	s := NewSettings(p)
	f, err := os.Open(lookLock(s))
	if err != nil {
		return ""
	}
	defer f.Close()
	err = syscall.Flock(int(f.Fd()), syscall.LOCK_SH|syscall.LOCK_NB)
	if err == nil {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		return "" // nobody holds it
	}
	data, _ := os.ReadFile(lookLock(s))
	if who := strings.TrimSpace(string(data)); who != "" {
		return who
	}
	return "a role session"
}

// AutoSyncRole is how a role's host takes part in autosync, for `orai status`:
// "looking", "standing by" (another host looks), "off", or "" where QMD is not used.
func AutoSyncRole(p *project.Project, role string, running bool) string {
	if !UsesQMD(p) {
		return ""
	}
	if p.Config.Shelf != nil && p.Config.Shelf.AutoSyncOff {
		return "off"
	}
	if !running {
		return ""
	}
	if holder := AutoSyncHolder(p); strings.HasPrefix(holder, role+" ") {
		return "looking"
	}
	return "standing by"
}

// autoSyncCheck is the doctor's view of autosync where QMD is used.
func autoSyncCheck(s *Settings) doctor.Check {
	const component = "shelf.autosync"
	if s.Project.Config.Shelf != nil && s.Project.Config.Shelf.AutoSyncOff {
		return doctor.New(component, doctor.Healthy, "off (autosync = false); after editing documents: "+s.Project.Next.Command("orai shelf sync"), "")
	}
	last := "no sync yet"
	if info, err := os.Stat(s.SyncedFile()); err == nil {
		last = "last sync " + info.ModTime().Format("2006-01-02 15:04:05")
	}
	holder := AutoSyncHolder(s.Project)
	if holder == "" {
		return doctor.New(component, doctor.Healthy, "on; no role session is looking now ("+last+")", "")
	}
	return doctor.New(component, doctor.Healthy, "on; "+holder+" looks over the documents ("+last+")", "")
}

// gitListFiles lists the files under dir that git does not ignore (tracked ones, and
// untracked ones not excluded by .gitignore, .git/info/exclude or the global excludes
// file) as slash paths relative to dir. An error means dir is not in a git work tree
// or git is missing.
var gitListFiles = func(dir string) ([]string, error) {
	out, err := exec.Command("git", "-C", dir, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ".").Output()
	if err != nil {
		return nil, err
	}
	var files []string
	for _, name := range strings.Split(string(out), "\x00") {
		if name != "" {
			files = append(files, name)
		}
	}
	return files, nil
}

// documentStamps maps each document AutoSync answers for to its modification time:
// files of a declared collection that match its pattern, that QMD indexes, and that
// git does not ignore. Outside a git work tree it walks the collection instead,
// skipping the folders QMD skips. Nothing stays open after it returns.
//
// usedGit remembers the collections git has listed. If git fails later for one of
// them, ok is false and the look should be skipped: a walk would add the ignored
// files and read as a change.
func (s *Settings) documentStamps(usedGit map[string]bool) (stamps map[string]time.Time, ok bool) {
	stamps = map[string]time.Time{}
	add := func(path string) {
		if !s.covers(path) {
			return
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			stamps[path] = info.ModTime()
		}
	}
	for _, name := range s.collectionNames() {
		root := s.Collections[name]
		if files, err := gitListFiles(root); err == nil {
			usedGit[root] = true
			for _, rel := range files {
				add(filepath.Join(root, filepath.FromSlash(rel)))
			}
			continue
		} else if usedGit[root] {
			return nil, false
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if path != root && (strings.HasPrefix(d.Name(), ".") || slices.Contains(qmdSkippedDirs, d.Name())) {
					return filepath.SkipDir
				}
				return nil
			}
			add(path)
			return nil
		})
	}
	return stamps, true
}

// covers reports whether path is (or was, for a removal) a document of a declared
// collection.
func (s *Settings) covers(path string) bool {
	for _, name := range s.collectionNames() {
		rel, err := filepath.Rel(s.Collections[name], path)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		// AutoSync runs for QMD only, and QMD never indexes these paths.
		if MatchPattern(s.Patterns[name], filepath.ToSlash(rel)) && !skippedByQMD(rel) {
			return true
		}
	}
	return false
}

func stamp() string { return time.Now().Format(time.RFC3339) }
