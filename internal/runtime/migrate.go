package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/state"
)

// A role is renamed or removed in orai.toml by the person (Orai never edits it); these
// carry what the old name left behind, as Terraform's `moved` block carries state to a
// new address. Nothing is deleted: a removed role's traces are archived.

// MigrationError is a refused rename or removal (exit code 2); nothing was changed.
type MigrationError struct{ msg string }

func (e *MigrationError) Error() string { return e.msg }

func refuse(format string, args ...any) error { return &MigrationError{fmt.Sprintf(format, args...)} }

// stateFiles are a role's saved conversation and notification state, then its records
// (notified ledger and its rotated copy, last hook run, cut turn, reminded requests); the lock is not carried (it is
// only a lock).
func stateFiles(p *project.Project, role string) []string {
	f := p.RoleFiles(role)
	return append([]string{f.State(), f.CodexDelivery(), f.ClaudeChannel()}, recordFiles(f)...)
}

func recordFiles(f state.RoleFiles) []string {
	return []string{f.Notified(), f.Notified() + ".1", f.Hook(), f.Turn(), f.Reminded()}
}

// isRecord reports a record file: a rename keeps the new name's own instead of refusing.
func isRecord(p *project.Project, role, file string) bool {
	for _, r := range recordFiles(p.RoleFiles(role)) {
		if r == file {
			return true
		}
	}
	return false
}

// traces lists what the old name left: its mailbox folder, state files and guide.
type traces struct {
	mailbox string
	states  []string
	guide   string
	envs    []string // mise.<name>.toml and mise.<name>.local.toml: the role's mise environment
}

func findTraces(p *project.Project, name string) traces {
	var t traces
	if dir := mail.Root(p.MailRoot()).Path("agents", name); isDir(dir) {
		t.mailbox = dir
	}
	for _, file := range stateFiles(p, name) {
		if isFile(file) {
			t.states = append(t.states, file)
		}
	}
	guide := filepath.Join(p.Root, filepath.FromSlash(GuideDir), name+".md")
	used := false
	for _, role := range p.Config.Roles {
		used = used || filepath.Clean(filepath.Join(p.Root, role.Guide)) == guide
	}
	if isFile(guide) && !used {
		t.guide = guide
	}
	if _, declared := p.Config.Roles[name]; !declared {
		for _, file := range []string{roleenv.File(name), roleenv.LocalFile(name)} {
			if path := filepath.Join(p.Root, file); isFile(path) {
				t.envs = append(t.envs, path)
			}
		}
	}
	return t
}

func (t traces) empty() bool {
	return t.mailbox == "" && len(t.states) == 0 && t.guide == "" && len(t.envs) == 0
}

func isDir(path string) bool { info, err := os.Stat(path); return err == nil && info.IsDir() }
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func checkRetired(p *project.Project, name string) error {
	if name == config.UserHandle {
		return refuse("%s is the user's mailbox, not a role", name)
	}
	if _, declared := p.Config.Roles[name]; declared {
		return refuse("%s is still declared in orai.toml; rename or remove it there first, then run this to carry what it left", name)
	}
	if state.Locked(p.RoleFiles(name)) {
		return refuse("%s is running; end that session first", name)
	}
	return nil
}

// RenameRole carries the mailbox, saved conversation and guide of a role renamed in
// orai.toml from old to new.
func RenameRole(p *project.Project, old, new string, dry bool, out io.Writer) error {
	if err := checkRetired(p, old); err != nil {
		return err
	}
	role, declared := p.Config.Roles[new]
	if !declared {
		return refuse("%s is not declared in orai.toml; rename the role there first (Orai does not edit orai.toml)", new)
	}
	if state.Locked(p.RoleFiles(new)) {
		return refuse("%s is running; end that session first", new)
	}
	t := findTraces(p, old)
	if t.empty() {
		return refuse("%s left nothing to carry (no mailbox, saved conversation or guide)", old)
	}
	root := mail.Root(p.MailRoot())
	var moves []move
	if t.mailbox != "" {
		target := root.Path("agents", new)
		err := filepath.WalkDir(t.mailbox, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(t.mailbox, path)
			dest := filepath.Join(target, rel)
			if _, err := os.Lstat(dest); err == nil {
				return refuse("%s already exists in %s's mailbox; nothing was moved", rel, new)
			}
			moves = append(moves, move{path, dest})
			return nil
		})
		if err != nil {
			return err
		}
	}
	for _, file := range t.states {
		dest := filepath.Join(filepath.Dir(file), new+file[len(filepath.Join(filepath.Dir(file), old)):])
		if isFile(dest) && isRecord(p, old, file) {
			fmt.Fprintf(out, "kept %s: %s has its own %s\n", rel(p, file), new, filepath.Base(dest))
			continue
		}
		if isFile(dest) {
			return refuse("%s already has %s (a conversation of its own); archive the old one with `orai role remove %s` instead", new, filepath.Base(dest), old)
		}
		moves = append(moves, move{file, dest})
	}
	if t.guide != "" {
		dest := filepath.Join(p.Root, role.Guide)
		if role.Guide != "" && !isFile(dest) {
			moves = append(moves, move{t.guide, dest})
		} else {
			fmt.Fprintf(out, "kept %s: %s has its own guide; merge what you need by hand\n", rel(p, t.guide), new)
		}
	}
	for _, file := range t.envs {
		dest := filepath.Join(filepath.Dir(file), strings.Replace(filepath.Base(file), "mise."+old+".", "mise."+new+".", 1))
		if isFile(dest) {
			fmt.Fprintf(out, "kept %s: %s has its own %s; merge what you need by hand\n", rel(p, file), new, filepath.Base(dest))
			continue
		}
		moves = append(moves, move{file, dest})
	}
	verb := "moved"
	if dry {
		verb = "would move"
	}
	for _, m := range moves {
		if !dry {
			if err := os.MkdirAll(filepath.Dir(m.to), 0o700); err != nil {
				return err
			}
			if err := os.Rename(m.from, m.to); err != nil {
				return fmt.Errorf("move %s: %w (moved so far stay where they are)", rel(p, m.from), err)
			}
		}
		if t.mailbox == "" || !within(m.from, t.mailbox) {
			fmt.Fprintf(out, "%s %s → %s\n", verb, rel(p, m.from), rel(p, m.to))
		}
	}
	if mailMoves := countWithin(moves, t.mailbox); mailMoves > 0 {
		fmt.Fprintf(out, "%s mailbox %s → %s (%d files)\n", verb, rel(p, t.mailbox), rel(p, root.Path("agents", new)), mailMoves)
	}
	if !dry {
		if t.mailbox != "" {
			removeEmptyDirs(t.mailbox)
		}
		_ = os.Remove(p.RoleFiles(old).Lock())
		if err := root.Retire(old); err != nil {
			return err
		}
		if err := mail.Init(root, p.Config.Handles()); err != nil {
			return err
		}
		if err := recordRetired(p, old, retired{To: new}); err != nil {
			return err
		}
	}
	fmt.Fprintf(out, "%d file(s) %s from %s to %s. Messages others sent keep %s in their headers (the format stays AMQ's).\n",
		len(moves), verb, old, new, old)
	return nil
}

// RemoveRole archives what a role removed from orai.toml left, under
// .orai/archive/<name>-<time>/. Nothing is deleted.
func RemoveRole(p *project.Project, name string, dry bool, out io.Writer) error {
	if err := checkRetired(p, name); err != nil {
		return err
	}
	t := findTraces(p, name)
	if t.empty() {
		return refuse("%s left nothing to archive", name)
	}
	archive := filepath.Join(p.StateDir(), "archive", name+"-"+strconv.FormatInt(time.Now().Unix(), 10))
	var items []string
	if t.mailbox != "" {
		items = append(items, t.mailbox)
	}
	items = append(items, t.states...)
	if t.guide != "" {
		items = append(items, t.guide)
	}
	items = append(items, t.envs...)
	verb := "archived"
	if dry {
		verb = "would archive"
	}
	for _, item := range items {
		dest := filepath.Join(archive, filepath.Base(item))
		if item == t.mailbox {
			dest = filepath.Join(archive, "mailbox")
		}
		if !dry {
			if err := state.PrivateDirs(archive); err != nil {
				return err
			}
			if err := os.Rename(item, dest); err != nil {
				return fmt.Errorf("archive %s: %w", rel(p, item), err)
			}
		}
		fmt.Fprintf(out, "%s %s → %s\n", verb, rel(p, item), rel(p, dest))
	}
	if !dry {
		_ = os.Remove(p.RoleFiles(name).Lock())
		if t.mailbox != "" {
			if err := mail.Root(p.MailRoot()).Retire(name); err != nil {
				return err
			}
		}
		if err := recordRetired(p, name, retired{Archived: rel(p, archive)}); err != nil {
			return err
		}
	}
	return nil
}

type move struct{ from, to string }

// retired is what became of a name rename or remove took away: the new name, or the
// archive its traces went to.
type retired struct {
	To       string `json:"to,omitempty"`
	Archived string `json:"archived,omitempty"`
	At       string `json:"at"`
}

// retiredFile records retired names. It is not under .orai/roles/: a <name>.json there
// is a role's state, which roles.leftover would read as a role named "renamed".
func retiredFile(p *project.Project) string { return filepath.Join(p.StateDir(), "renamed-roles.json") }

func readRetired(p *project.Project) map[string]retired {
	names := map[string]retired{}
	if data, err := os.ReadFile(retiredFile(p)); err == nil {
		_ = json.Unmarshal(data, &names)
	}
	return names
}

func recordRetired(p *project.Project, name string, r retired) error {
	names := readRetired(p)
	r.At = time.Now().UTC().Format(time.RFC3339)
	names[name] = r
	return state.WriteJSON(retiredFile(p), names)
}

// RetiredHint says what became of a name that is not declared, from what rename and
// remove recorded: "dev was renamed to engineer" or "dev was removed (archived in …)".
// It is empty for a declared name or one with no record.
func RetiredHint(p *project.Project, name string) string {
	if _, declared := p.Config.Roles[name]; declared || name == config.UserHandle {
		return ""
	}
	r, ok := readRetired(p)[name]
	switch {
	case !ok:
		return ""
	case r.To != "":
		return fmt.Sprintf("%s was renamed to %s (`orai role rename`); send to %s", name, r.To, r.To)
	default:
		return fmt.Sprintf("%s was removed (`orai role remove`; what it left is in %s)", name, r.Archived)
	}
}

func within(path, dir string) bool {
	r, err := filepath.Rel(dir, path)
	return err == nil && r != ".." && !filepath.IsAbs(r) && (len(r) < 3 || r[:3] != "../")
}

func countWithin(moves []move, dir string) int {
	n := 0
	for _, m := range moves {
		if dir != "" && within(m.from, dir) {
			n++
		}
	}
	return n
}

func rel(p *project.Project, path string) string {
	if r, err := filepath.Rel(p.Root, path); err == nil {
		return filepath.ToSlash(r)
	}
	return path
}

// removeEmptyDirs removes dir and its subfolders when they hold no files.
func removeEmptyDirs(dir string) {
	var dirs []string
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			dirs = append(dirs, path)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		if err := os.Remove(dirs[i]); err != nil && !errors.Is(err, fs.ErrNotExist) {
			continue // not empty: something was left, keep it
		}
	}
}
