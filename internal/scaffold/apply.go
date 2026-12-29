package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// Action is one planned filesystem change.
type Action struct {
	Description string
	Path        string
	Data        []byte
	Mode        os.FileMode // ignored when the file already exists: its current mode wins
	Backup      bool
	Symlink     string       // relative link target; mutually exclusive with Data/Run
	Run         func() error // delegated action (git init, mailbox init); mutually exclusive with Data/Symlink
	Guidance    bool         // the skill, the AGENTS.md block or a role guide: what `orai doctor` calls guidance
	Remove      bool         // move Path into the backup run instead of writing it
	// Worktree, when set, is the branch of a git worktree to add at Path with
	// WorktreeArgs (`git worktree add ...` run in the project folder).
	Worktree     string
	WorktreeArgs []string
}

// Apply carries out actions in order and records them as one backup run (see
// ApplyRecorded); the run's manifest is written when anything changed.
func Apply(root string, actions []Action, done func(Action)) error {
	run := backup.New(root, version.String())
	err := ApplyRecorded(root, actions, run, done)
	if closeErr := run.Close(); err == nil {
		err = closeErr
	}
	return err
}

// ApplyRecorded carries out actions in order. Each write is atomic; the plan as a whole
// is not (a later action can still fail after earlier ones succeeded). Shared project
// folders get normal permissions; anything under the project's state directory (.orai)
// stays private (0700 dirs, 0600 files by default, or an action's own Mode). Every
// change is recorded in run: a file replaced is kept there first, so `orai setup
// --restore` can put it back. done is called once per action, only after that action
// has fully succeeded.
func ApplyRecorded(root string, actions []Action, run *backup.Run, done func(Action)) error {
	for _, action := range actions {
		rel, err := filepath.Rel(root, action.Path)
		if err != nil {
			return err
		}
		parts := strings.Split(filepath.ToSlash(rel), "/")
		underState := false
		for _, p := range parts {
			if p == project.StateName {
				underState = true
				break
			}
		}
		if action.Worktree != "" {
			cmd := exec.Command("git", append([]string{"-C", root, "worktree", "add"}, action.WorktreeArgs...)...)
			if out, err := cmd.CombinedOutput(); err != nil {
				return fmt.Errorf("git worktree add %s: %v: %s", action.Path, err, strings.TrimSpace(string(out)))
			}
			if err := run.Worktree(action.Path, action.Worktree); err != nil {
				return err
			}
			if done != nil {
				done(action)
			}
			continue
		}
		if action.Remove {
			if err := run.Move(action.Path); err != nil {
				return err
			}
			if done != nil {
				done(action)
			}
			continue
		}
		kept := ""
		_, statErr := os.Lstat(action.Path)
		existed := statErr == nil
		if existed && action.Run == nil {
			if kept, err = run.Save(action.Path); err != nil {
				return err
			}
		}
		if !underState {
			if err := os.MkdirAll(filepath.Dir(action.Path), 0o777); err != nil {
				return err
			}
		}
		switch {
		case action.Run != nil:
			if err := action.Run(); err != nil {
				return err
			}
			if err := run.Ran(action.Description, "not undone by --restore"); err != nil {
				return err
			}
		case action.Symlink != "":
			if err := os.Symlink(action.Symlink, action.Path); err != nil {
				return err
			}
			if err := run.Created(action.Path, []byte(action.Symlink)); err != nil {
				return err
			}
		default:
			mode := action.Mode
			if mode == 0 {
				mode = 0o644
			}
			if info, err := os.Stat(action.Path); err == nil {
				mode = info.Mode().Perm()
			}
			if underState {
				if err := state.AtomicWrite(action.Path, action.Data, mode); err != nil {
					return err
				}
			} else {
				if err := state.WriteReplace(action.Path, action.Data, mode); err != nil {
					return err
				}
			}
			if existed {
				err = run.Changed(action.Path, backup.OpUpdate, kept, action.Data)
			} else {
				err = run.Created(action.Path, action.Data)
			}
			if err != nil {
				return err
			}
		}
		if done != nil {
			done(action)
		}
	}
	return nil
}

// initializing reports a plan that starts with `git init`: there is no commit yet.
func initializing(actions []Action) bool {
	return len(actions) > 0 && actions[0].Run != nil && strings.HasPrefix(actions[0].Description, "Initialize")
}
