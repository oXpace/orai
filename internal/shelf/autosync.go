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
	"time"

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
// at start.
//
// It looks instead of watching: a kqueue watch (macOS) holds a file handle for every
// file in a watched folder, and in a large repository that filled the system's file
// table (issues 36, 42-46). A look holds no handle once it returns and lists only what
// QMD would index and git does not ignore (see documentStamps).
//
// It never builds a shelf that was not built (`orai shelf init` stays a user step),
// writes nothing to the terminal (the provider owns it; output goes to
// .orai/shelf/autosync.log), and gives way when another orai shelf command holds the
// lock, trying again later. Several roles may run it at once: the lock serializes them
// and the sync marker lets a later one skip what an earlier one already did.
func AutoSync(ctx context.Context, p *project.Project) {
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

	var changed time.Time        // last change seen that no sync has covered yet
	usedGit := map[string]bool{} // collections git has listed once
	seen, _ := s.documentStamps(usedGit)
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
	ticker := time.NewTicker(autoSyncDebounce)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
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
			changed = time.Time{} // another role's sync already covered it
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
