// Package backup records what `orai setup` changed, so it can be undone: each run that
// changes something gets .orai/backups/<stamp>/ with the originals it replaced and a
// manifest.json listing every entry in the order it happened. Restore undoes a run in
// reverse, first saving the current state as a new run, and skips any entry whose file
// changed since setup left it.
package backup

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/state"
)

// Ops an entry records.
const (
	OpCreate   = "create"   // setup made the file; undo removes it
	OpUpdate   = "update"   // setup rewrote a file; undo puts the original back
	OpEdit     = "edit"     // setup changed lines of someone else's file; undone like update
	OpMove     = "move"     // setup moved the item into the backup; undo moves it back
	OpReturned = "returned" // a restore put the item back; undo moves it away again
	OpRun      = "run"      // setup ran a command or changed a process; never undone
	OpWorktree = "worktree" // setup added a git worktree; undo removes it when it is clean (the branch stays)
)

// Entry is one change of a run.
type Entry struct {
	Path    string `json:"path"` // relative to the project folder inside it, absolute outside
	Op      string `json:"op"`
	Backup  string `json:"backup,omitempty"` // the original, relative to the run's folder
	SHA256  string `json:"sha256,omitempty"` // what setup left (a link: its target; a folder: its tree)
	Link    string `json:"link,omitempty"`   // the link target, when the item was a link
	Command string `json:"command,omitempty"`
	Note    string `json:"note,omitempty"`
}

// Manifest is a run's record.
type Manifest struct {
	Version   string  `json:"orai_version"`
	Created   string  `json:"created"`
	RestoreOf string  `json:"restore_of,omitempty"`
	Entries   []Entry `json:"entries"`
}

// ManifestName is the record's file name inside a run's folder.
const ManifestName = "manifest.json"

// Dir is where a project keeps its backup runs.
func Dir(root string) string { return filepath.Join(root, ".orai", "backups") }

// Run collects one setup run's entries. Its folder is made on the first change, so a run
// that changes nothing leaves no folder.
type Run struct {
	Root, Stamp, Folder string
	Manifest            Manifest
}

// stampFormat names a run by the second it started.
const stampFormat = "20060102T150405"

// New starts a run for root; version names the Orai that records it.
func New(root, version string) *Run {
	return &Run{Root: root, Manifest: Manifest{Version: version, Created: time.Now().Format(time.RFC3339)}}
}

// folder makes the run's folder on first use: <stamp>, or <stamp>-2 and on when a run of
// the same second exists.
func (r *Run) folder() (string, error) {
	if r.Folder != "" {
		return r.Folder, nil
	}
	base := time.Now().Format(stampFormat)
	if err := state.PrivateDirs(Dir(r.Root)); err != nil {
		return "", err
	}
	for n := 1; ; n++ {
		stamp := base
		if n > 1 {
			stamp = fmt.Sprintf("%s-%d", base, n)
		}
		dir := filepath.Join(Dir(r.Root), stamp)
		if err := os.Mkdir(dir, 0o700); err == nil {
			r.Stamp, r.Folder = stamp, dir
			return dir, nil
		} else if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
	}
}

// Shown is how an entry names path: relative inside the project folder, else absolute.
func (r *Run) Shown(path string) string {
	if rel, err := filepath.Rel(r.Root, path); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return filepath.ToSlash(rel)
	}
	return path
}

// Abs is the absolute path of an entry's Path.
func (r *Run) Abs(shown string) string {
	if filepath.IsAbs(shown) {
		return shown
	}
	return filepath.Join(r.Root, filepath.FromSlash(shown))
}

// backupRel is where an item's original goes inside the run's folder: the project path
// for project files (the layout earlier versions used), and the absolute path under
// "outside/" for anything else.
func (r *Run) backupRel(path string) string {
	shown := r.Shown(path)
	if filepath.IsAbs(shown) {
		return filepath.ToSlash(filepath.Join("outside", strings.TrimPrefix(shown, string(filepath.Separator))))
	}
	return shown
}

// Save copies the current file at path into the run and returns its place there, or ""
// when there is no file (nothing to keep).
func (r *Run) Save(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	dir, err := r.folder()
	if err != nil {
		return "", err
	}
	rel := r.backupRel(path)
	target := filepath.Join(dir, filepath.FromSlash(rel))
	if info.Mode()&os.ModeSymlink != 0 {
		link, err := os.Readlink(path)
		if err != nil {
			return "", err
		}
		if err := state.PrivateDirs(filepath.Dir(target)); err != nil {
			return "", err
		}
		return rel, os.Symlink(link, target)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return rel, state.AtomicWrite(target, data, 0o600)
}

func (r *Run) add(e Entry) { r.Manifest.Entries = append(r.Manifest.Entries, e) }

// Created records a file setup made with data.
func (r *Run) Created(path string, data []byte) error {
	if _, err := r.folder(); err != nil {
		return err
	}
	r.add(Entry{Path: r.Shown(path), Op: OpCreate, SHA256: sum(data)})
	return nil
}

// Changed records a file setup rewrote (op update or edit) after Save kept the original.
func (r *Run) Changed(path, op, backup string, data []byte) error {
	if _, err := r.folder(); err != nil {
		return err
	}
	r.add(Entry{Path: r.Shown(path), Op: op, Backup: backup, SHA256: sum(data)})
	return nil
}

// Worktree records a git worktree setup added at path on branch.
func (r *Run) Worktree(path, branch string) error {
	if _, err := r.folder(); err != nil {
		return err
	}
	r.add(Entry{Path: r.Shown(path), Op: OpWorktree, Note: "branch " + branch})
	return nil
}

// Ran records a command or process change; it is never undone.
func (r *Run) Ran(command, note string) error {
	if _, err := r.folder(); err != nil {
		return err
	}
	r.add(Entry{Path: ".", Op: OpRun, Command: command, Note: note})
	return nil
}

// Move takes the item at path (a file, a folder or a link, which moves as a link) out of
// its place into the run, and records it. A move across volumes copies, then removes.
func (r *Run) Move(path string) error {
	dir, err := r.folder()
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	e := Entry{Path: r.Shown(path), Op: OpMove, Backup: r.backupRel(path)}
	if info.Mode()&os.ModeSymlink != 0 {
		if e.Link, err = os.Readlink(path); err != nil {
			return err
		}
	}
	if e.SHA256, err = Tree(path); err != nil {
		return err
	}
	if err := moveItem(path, filepath.Join(dir, filepath.FromSlash(e.Backup))); err != nil {
		return err
	}
	r.add(e)
	return nil
}

// Close writes the manifest when the run recorded anything. A folder that holds only
// copies and no entry (a step failed after keeping its original) is removed, so it is
// not mistaken for a backup from before 0.10.
func (r *Run) Close() error {
	if len(r.Manifest.Entries) == 0 {
		if r.Folder != "" {
			return os.RemoveAll(r.Folder)
		}
		return nil
	}
	dir, err := r.folder()
	if err != nil {
		return err
	}
	return state.WriteJSON(filepath.Join(dir, ManifestName), r.Manifest)
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

// Tree is the hash of what is at path: a file's bytes, a link's target, or a folder's
// sorted entries with their contents. "" when nothing is there.
func Tree(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		link, err := os.Readlink(path)
		return sum([]byte(link)), err
	case !info.IsDir():
		data, err := os.ReadFile(path)
		return sum(data), err
	}
	h := sha256.New()
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(path, p)
		io.WriteString(h, filepath.ToSlash(rel)+"\x00")
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			io.WriteString(h, "link:"+link+"\x00")
		case d.Type().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			h.Write(data)
			io.WriteString(h, "\x00")
		}
		return nil
	})
	return hex.EncodeToString(h.Sum(nil)), err
}

// moveItem renames from to to, copying then removing when the rename crosses volumes.
func moveItem(from, to string) error {
	if err := state.PrivateDirs(filepath.Dir(to)); err != nil {
		return err
	}
	if err := os.Rename(from, to); err == nil {
		return nil
	}
	if err := copyItem(from, to); err != nil {
		os.RemoveAll(to)
		return err
	}
	return os.RemoveAll(from)
}

func copyItem(from, to string) error {
	info, err := os.Lstat(from)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		link, err := os.Readlink(from)
		if err != nil {
			return err
		}
		return os.Symlink(link, to)
	case info.IsDir():
		if err := os.MkdirAll(to, info.Mode().Perm()|0o700); err != nil {
			return err
		}
		entries, err := os.ReadDir(from)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyItem(filepath.Join(from, e.Name()), filepath.Join(to, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, info.Mode().Perm())
}

// Listed is one run as `orai setup --backups` shows it.
type Listed struct {
	Stamp      string   `json:"stamp"`
	Folder     string   `json:"folder"`
	Entries    int      `json:"entries"`
	Paths      []string `json:"paths,omitempty"`
	RestoreOf  string   `json:"restore_of,omitempty"`
	Restorable bool     `json:"restorable"`
}

// List returns the runs, newest first. A folder without a manifest (from before 0.10)
// is listed as not restorable.
func List(root string) ([]Listed, error) {
	entries, err := os.ReadDir(Dir(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var runs []Listed
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		folder := filepath.Join(Dir(root), e.Name())
		item := Listed{Stamp: e.Name(), Folder: folder}
		if m, err := ReadManifest(folder); err == nil {
			item.Restorable, item.Entries, item.RestoreOf = true, len(m.Entries), m.RestoreOf
			for _, entry := range m.Entries {
				if entry.Op != OpRun {
					item.Paths = append(item.Paths, entry.Path)
				}
			}
		}
		runs = append(runs, item)
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].Stamp > runs[j].Stamp })
	return runs, nil
}

// ReadManifest reads a run folder's manifest.
func ReadManifest(folder string) (Manifest, error) {
	var m Manifest
	data, err := os.ReadFile(filepath.Join(folder, ManifestName))
	if err != nil {
		return m, err
	}
	return m, json.Unmarshal(data, &m)
}

// Mark is the number of entries so far, for Undo.
func (r *Run) Mark() int { return len(r.Manifest.Entries) }

// Undo reverses the entries recorded since mark (a step that failed halfway) and drops
// them from the run: rewritten files get their originals back, made files go, moved
// items come back. It returns the first error it meets, after trying every entry.
func (r *Run) Undo(mark int) error {
	var first error
	keep := func(err error) {
		if err != nil && first == nil {
			first = err
		}
	}
	for i := len(r.Manifest.Entries) - 1; i >= mark; i-- {
		e := r.Manifest.Entries[i]
		path := r.Abs(e.Path)
		switch e.Op {
		case OpCreate:
			keep(os.RemoveAll(path))
		case OpUpdate, OpEdit:
			if e.Backup != "" {
				before, _ := os.Lstat(path)
				os.Remove(path)
				keep(copyItem(filepath.Join(r.Folder, filepath.FromSlash(e.Backup)), path))
				// The kept copy is private (0600); the file keeps the mode it has.
				if after, _ := os.Lstat(path); before != nil && after != nil && before.Mode().IsRegular() && after.Mode().IsRegular() {
					keep(os.Chmod(path, before.Mode().Perm()))
				}
			}
		case OpMove:
			keep(moveItem(filepath.Join(r.Folder, filepath.FromSlash(e.Backup)), path))
		}
	}
	r.Manifest.Entries = r.Manifest.Entries[:mark]
	return first
}

// JSON encodes settings for a file people read: two-space indentation and <, > and &
// left as they are.
func JSON(value any) ([]byte, error) {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(value); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
}
