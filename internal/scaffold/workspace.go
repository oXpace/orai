package scaffold

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
)

// mailboxAction returns the action that brings the project's mailbox root up to date
// with the configured roles, or nil when it already covers every handle.
func mailboxAction(root string, cfg *config.Config) *Action {
	handles := cfg.Handles()
	mailRoot := mail.Root(filepath.Join(root, project.MailName, cfg.Session))
	if mailRoot.Initialized() && len(mailRoot.Missing(handles)) == 0 {
		return nil
	}
	return &Action{
		Description: fmt.Sprintf("Initialize mailboxes %s/%s", project.MailName, cfg.Session),
		Path:        string(mailRoot),
		Run:         func() error { return mail.Init(mailRoot, handles) },
	}
}

// gitAction returns the action that turns a bare folder into a Git repository, or nil
// when root is already inside one (a monorepo subproject is left alone).
func gitAction(root, branch string) *Action {
	if project.WorktreeRoot(root) != "" {
		return nil
	}
	return &Action{
		Description: fmt.Sprintf("Initialize a Git repository on branch %s", branch),
		Path:        filepath.Join(root, ".git"),
		Run: func() error {
			cmd := exec.Command("git", "init", "-q", "-b", branch)
			cmd.Dir = root
			out, err := cmd.CombinedOutput()
			if err != nil {
				msg := strings.TrimSpace(string(out))
				if msg == "" {
					msg = err.Error()
				}
				return fmt.Errorf("git init failed: %s", msg)
			}
			return nil
		},
	}
}

// RoleBranch is the branch setup checks a role's own worktree out on.
func RoleBranch(role string) string { return "orai/" + role }

// gitIn runs git in dir; tests use real repositories.
func gitIn(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// roleWorkspaces plans each role's own workspace (create-role-worktrees,
// role-mise-environment): the git worktree on orai/<role> when the folder is missing,
// the .miserc.local.toml there that selects the role's mise environment, and the role's
// mise.<role>.toml when the project uses mise and has none. A role in the project folder
// (worktree ".") gets its environment in role sessions only: a selection file there
// would apply to every shell in the main checkout.
func roleWorkspaces(root string, cfg *config.Config, noCommit bool, regular func(string) (string, bool)) ([]Action, []string) {
	var actions []Action
	var notes []string
	top, gitErr := gitIn(root, "rev-parse", "--show-toplevel")
	if resolved, err := filepath.EvalSymlinks(top); err == nil {
		top = resolved
	}
	isTop := gitErr == nil && top == root
	hasHead := false
	if isTop && !noCommit {
		_, err := gitIn(root, "rev-parse", "--verify", "--quiet", "HEAD")
		hasHead = err == nil
	}
	usesMise := false
	for _, name := range []string{"mise.toml", ".mise.toml", "mise.local.toml", ".config/mise.toml", ".mise/config.toml"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			usesMise = true
		}
	}
	names := cfg.RoleNames()
	for _, name := range names {
		role := cfg.Roles[name]
		if usesMise {
			if p, ok := regular(roleenv.File(name)); ok {
				if _, err := os.Stat(p); err != nil {
					actions = append(actions, Action{Description: "Create " + roleenv.File(name) + " (role " + name + "'s mise environment; commit it)", Path: p, Data: []byte(roleenv.Stub(name)), Mode: 0o644})
				}
			}
		}
		if role.Worktree == "" || role.Worktree == "." {
			continue
		}
		dir := filepath.Join(root, filepath.FromSlash(role.Worktree))
		_, statErr := os.Stat(dir)
		exists := statErr == nil
		if !exists {
			switch {
			case !isTop && !noCommit:
				continue // not a git project (or a subfolder of one): the role's folder is the user's to make
			case !hasHead:
				notes = append(notes, "Make the first commit, then `orai setup` adds the worktree "+role.Worktree+" for role "+name)
				continue
			}
			branch := RoleBranch(name)
			args := []string{dir, branch}
			how := "existing branch " + branch
			if _, err := gitIn(root, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err != nil {
				if _, rerr := gitIn(root, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch); rerr == nil {
					args, how = []string{"--track", "-b", branch, dir, "origin/" + branch}, "new branch "+branch+" tracking origin/"+branch
				} else {
					args, how = []string{"-b", branch, dir, "HEAD"}, "new branch "+branch+" from HEAD"
				}
			}
			actions = append(actions, Action{Description: "Add worktree " + role.Worktree + " for role " + name + " (" + how + ")",
				Path: dir, Worktree: branch, WorktreeArgs: args})
		}
		rel := strings.TrimSuffix(filepath.ToSlash(role.Worktree), "/") + "/" + roleenv.Miserc
		p, ok := regular(rel)
		if !ok {
			continue
		}
		var current []byte
		if exists {
			current, _ = os.ReadFile(p)
		}
		wanted := roleenv.MisercText(roleenv.MisercEnv(current), names, name)
		if string(current) != wanted {
			verb := "Create "
			if len(current) > 0 {
				verb = "Update "
			}
			actions = append(actions, Action{Description: verb + rel + " (selects role " + name + "'s mise environment there)", Path: p, Data: []byte(wanted), Mode: 0o644, Backup: len(current) > 0})
		}
	}
	return actions, notes
}
