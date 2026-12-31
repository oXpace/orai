package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/desktop"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
	"github.com/oXpace/orai/internal/work"
)

// ProviderArgs returns the provider argv and the session id bound before launch (Claude fresh).
func ProviderArgs(p *project.Project, role config.Role, savedID string) ([]string, string) {
	prompt := Kickoff(p, role, savedID != "")
	if role.Provider == "codex" {
		// Effort, hook and MCP servers go into the role's Codex config files.
		return providers.CodexArgs(role, savedID, prompt, p.Root), ""
	}
	servers := MCPServers(p, role)
	args, bound := providers.ClaudeArgs(role, savedID, NewUUID(), prompt, HookCommand(p), p.Root, servers,
		p.Name()+"/"+role.Name, []string{Executable(), "_channel"})
	if savedID != "" {
		bound = ""
	}
	return args, bound
}

// insidePath reports whether dir is root or a folder under it, comparing both with
// symbolic links resolved, so a link inside root that points elsewhere is outside.
func insidePath(dir, root string) bool {
	if dir == "" || root == "" {
		return false
	}
	rd, _ := filepath.EvalSymlinks(dir)
	rr, _ := filepath.EvalSymlinks(root)
	if rd == "" {
		rd = filepath.Clean(dir)
	}
	if rr == "" {
		rr = filepath.Clean(root)
	}
	rel, err := filepath.Rel(rr, rd)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// ValidateSaved accepts only the exact recorded conversation; never "latest".
func ValidateSaved(saved map[string]any, role config.Role, cwd string) error {
	if saved == nil {
		return nil
	}
	if str(saved, "provider") != role.Provider || str(saved, "cwd") != cwd {
		return errors.New("saved provider/worktree changed; inspect state and use --fresh")
	}
	if str(saved, "session_id") == "" {
		return errors.New("previous identity was not captured. Review CLI hook trust, then use --fresh")
	}
	if _, err := CanonicalUUID(str(saved, "session_id")); err != nil {
		return err
	}
	transcript := str(saved, "transcript")
	if info, err := os.Stat(transcript); transcript == "" || err != nil || !info.Mode().IsRegular() {
		return errors.New("saved conversation transcript is unavailable; restore it or use --fresh")
	}
	return nil
}

func RoleWorktree(p *project.Project, role config.Role) (string, error) {
	cwd := filepath.Join(p.Root, role.Worktree)
	if resolved, err := filepath.EvalSymlinks(cwd); err == nil {
		cwd = resolved
	}
	if info, err := os.Stat(cwd); err != nil || !info.IsDir() {
		return "", fmt.Errorf("missing role worktree: %s", cwd)
	}
	return cwd, nil
}

// CheckWorktree: a separate role directory must be a worktree root, on its declared
// branch. worktree = "." is the project root itself, which may be a repo subdirectory.
func CheckWorktree(role config.Role, cwd string) error {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return fmt.Errorf("cannot run git: %v", err)
		}
		if role.Branch != "" {
			return fmt.Errorf("%s declares branch %q but %s is not a Git worktree", role.Name, role.Branch, cwd)
		}
		return nil
	}
	top := strings.TrimSpace(string(out))
	if resolved, err := filepath.EvalSymlinks(top); err == nil {
		top = resolved
	}
	if role.Worktree != "." && top != cwd {
		return errors.New("role directory is not a Git worktree root")
	}
	if role.Branch != "" {
		cmd := exec.Command("git", "branch", "--show-current")
		cmd.Dir = cwd
		current, err := cmd.Output()
		if err != nil || strings.TrimSpace(string(current)) != role.Branch {
			return fmt.Errorf("%s worktree must be on branch %s", role.Name, role.Branch)
		}
	}
	return nil
}

func interactive() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Launch starts or exactly resumes a role and blocks until its CLI exits. out gets only
// the dry run's JSON; what a person reads goes to notices, and quiet leaves the warnings.
func Launch(p *project.Project, roleName string, fresh, dry, quiet bool, out, notices io.Writer) (int, error) {
	if role, _ := RoleIdentity(); role != "" {
		return 1, errors.New("already inside an Orai role session; start roles from a normal terminal")
	}
	role, err := findRole(p, roleName)
	if err != nil {
		return 2, err
	}
	cwd, err := RoleWorktree(p, role)
	if err != nil {
		return 1, err
	}
	if err := CheckWorktree(role, cwd); err != nil {
		return 1, err
	}
	files := p.RoleFiles(role.Name)
	var saved map[string]any
	if !fresh {
		if saved, err = state.ReadJSON(files.State()); err != nil {
			return 1, err
		}
	}
	if err := ValidateSaved(saved, role, cwd); err != nil {
		return 1, err
	}
	savedID := str(saved, "session_id")
	args, bound := ProviderArgs(p, role, savedID)
	if dry {
		var sid any
		if savedID != "" {
			sid = savedID
		}
		plan := map[string]any{"project": p.Root, "role": role.Name, "cwd": cwd,
			"resume": savedID != "", "session_id": sid, "mail_root": p.MailRoot(), "command": args}
		if role.Provider == "codex" {
			plan["codex_config"] = CodexConfigPaths(p, role, cwd) // written at launch, not by --dry-run
		}
		data, _ := json.MarshalIndent(plan, "", "  ")
		fmt.Fprintln(out, string(data))
		return 0, nil
	}
	if !interactive() {
		return 1, errors.New("run orai in an interactive terminal; --dry-run is non-interactive")
	}
	binary, err := exec.LookPath(args[0])
	if err != nil {
		return 1, fmt.Errorf("%s is not installed: %w", args[0], err)
	}
	// The hook runs the orai on PATH. Without one no identity is captured, so the run
	// could not be resumed or notified.
	hookOrai := hookBinary()
	if hookOrai == "" {
		return 1, errors.New("orai is not on PATH, so the session start hook cannot record the conversation; " +
			"put it on PATH (mise activate, or the folder orai is installed in) and start again")
	}
	lock, err := state.RoleLock(files)
	if err != nil {
		return 1, err
	}
	defer lock.Close()
	root := mail.Root(p.MailRoot())
	var added []string
	if root.Initialized() {
		added = root.Missing(p.Config.Handles())
	}
	if err := mail.Init(root, p.Config.Handles()); err != nil {
		return 1, err
	}
	// A reopened conversation may predate the rules it now runs under; a new one reads
	// them. Running roles hear about a newer Orai from this launch too (#126).
	if fresh || savedID == "" {
		_ = startRules(p, role)
	} else {
		_ = noteRules(p, role, false)
	}
	_ = AnnounceRules(p)
	var configNotes []string
	if role.Provider == "codex" {
		if configNotes, err = WriteCodexConfig(p, role, cwd); err != nil {
			return 1, err
		}
	}
	previous, err := state.ReadJSON(files.State())
	if err != nil {
		return 1, err
	}
	next := map[string]any{}
	for key, value := range saved {
		next[key] = value
	}
	if fresh && previous != nil {
		if err := files.Archive(previous); err != nil {
			return 1, err
		}
	}
	nonce := NewUUID()
	next["role"], next["provider"], next["cwd"], next["nonce"] = role.Name, role.Provider, cwd, nonce
	next["status"], next["captured_at"], next["owner_pid"] = "starting", nil, os.Getpid()
	if bound != "" {
		next["session_id"] = bound
	}
	if err := state.WriteJSON(files.State(), next); err != nil {
		return 1, err
	}
	env, envWarning := sessionEnv(p, role, cwd, nonce)
	screen := newView(notices, quiet)
	pending, _ := pendingCount(root, role.Name)
	screen.started(p, role, savedID, pending, added)
	if GuidanceStale(p) {
		screen.warn(staleGuidance(p))
	}
	for _, note := range configNotes {
		screen.warn(note)
	}
	if envWarning != "" {
		screen.warn(envWarning)
	}
	if role.Provider == "claude" {
		if off := providers.ChannelsOffBy(env); off != "" {
			screen.warn(off + "가 켜져 있어 Claude Code가 새 메시지 알림을 받지 않음 → 알림을 받으려면 이 변수 없이 다시 실행")
		}
	}
	// The orai on PATH may be a version manager's shim (mise links it to mise itself), so
	// a different path proves nothing: ask it which version it runs.
	if !sameFile(hookOrai, Executable()) {
		switch other := hookVersion(hookOrai, cwd); {
		case other == "":
			screen.warn("PATH의 orai를 실행하지 못함 → hook이 대화를 기록하지 못할 수 있음: " + hookOrai)
		case other != "orai "+version.String():
			screen.warn("hook은 PATH의 다른 orai가 처리: " + other + " (" + hookOrai + ")")
		}
	}
	cmd := exec.Command(binary, args[1:]...)
	cmd.Dir, cmd.Env = cwd, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	// The lock stays with this process, which waits for the provider. It is not handed
	// to the provider: a daemon the provider starts would inherit it and keep the role
	// "running" after the run ended (#141).
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(signals)
	if err := cmd.Start(); err != nil {
		// Nothing started: keep the previous resumable identity instead of a stale "starting".
		if previous == nil {
			_ = os.Remove(files.State())
		} else {
			_ = state.WriteJSON(files.State(), previous)
		}
		return 1, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	background := make(chan struct{})
	go func() {
		defer close(background)
		Background(ctx, p, role)
	}()
	notified := make(chan struct{})
	go func() {
		defer close(notified)
		if role.Provider != "codex" {
			return
		}
		notifier := &providers.CodexNotifier{Files: files, Nonce: nonce,
			Pending: func() ([]string, error) {
				// A due follow-up timer becomes a notice first (see channel.FromEnv).
				_, _ = work.PromoteFollowUps(root, role.Name, time.Now())
				return root.Pending(role.Name)
			}, Queue: providers.CodexQueue(env),
			Header: func(id string) mail.Head { return root.Head(role.Name, id) },
			UserNotice: &providers.UserNotice{Files: p.RoleFiles(config.UserHandle), Provider: "codex", Nonce: nonce,
				Pending: func() ([]string, error) { return root.Pending(config.UserHandle) },
				Passive: func(id string) bool { return root.Passive(config.UserHandle, id) },
				Header:  func(id string) mail.Header { return root.Unread(config.UserHandle, id) },
				Show:    desktop.Notifier()}}
		if err := root.Watch(ctx, role.Name, 2*time.Second, notifier.Step); err != nil {
			ticker := time.NewTicker(2 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					notifier.Step()
				}
			}
		}
	}()
	go forwardSignals(ctx, signals, func() { _ = cmd.Process.Signal(syscall.SIGTERM) })
	waitErr := cmd.Wait()
	cancel()
	select {
	case <-notified:
	case <-time.After(22 * time.Second):
	}
	select {
	case <-background:
	case <-time.After(5 * time.Second):
	}
	current, _ := state.ReadJSON(files.State())
	if current == nil {
		current = next
	}
	current["status"], current["stopped_at"] = "stopped", float64(time.Now().UnixNano())/1e9
	_ = state.WriteJSON(files.State(), current)
	code, runErr := 0, waitErr
	if exit, ok := waitErr.(*exec.ExitError); ok {
		code, runErr = exit.ExitCode(), nil
	} else if waitErr != nil {
		code = 1
	}
	captured := str(current, "nonce") == nonce && current["captured_at"] != nil
	screen.stopped(p, role, judgeNextRun(p, role), captured, code)
	return code, runErr
}

// forwardSignals ends the provider on a signal until ctx is done. The caller keeps
// catching signals after that: one that arrives while the run is being closed must not
// end Orai before it records the role as stopped.
func forwardSignals(ctx context.Context, signals <-chan os.Signal, end func()) {
	for {
		select {
		case <-ctx.Done():
			return
		case sig := <-signals:
			if sig != syscall.SIGINT { // the terminal already delivers SIGINT to the child
				end()
			}
		}
	}
}
