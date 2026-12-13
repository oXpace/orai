package runtime

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// recordHookRun keeps when the SessionStart hook last captured the role, and which orai
// handled it, in a file of its own: the role state resets captured_at at every launch
// and --fresh archives it, while a run whose hook never fires is the case to see.
func recordHookRun(files state.RoleFiles, provider string, now time.Time) {
	_ = state.WriteJSON(files.Hook(), map[string]any{"ran_at": float64(now.Unix()), "provider": provider,
		"orai": version.String()})
}

// HookRun is the last recorded hook capture of a role.
type HookRun struct {
	Role  string    `json:"role"`
	At    time.Time `json:"at"`
	Orai  string    `json:"orai,omitempty"`
	Valid bool      `json:"-"`
}

func lastHookRun(p *project.Project, role string) HookRun {
	value, _ := state.ReadJSON(p.RoleFiles(role).Hook())
	at, ok := value["ran_at"].(float64)
	if !ok {
		return HookRun{Role: role}
	}
	orai, _ := value["orai"].(string)
	return HookRun{Role: role, At: time.Unix(int64(at), 0), Orai: orai, Valid: true}
}

func (h HookRun) text(now time.Time) string {
	if !h.Valid {
		return "no hook run recorded"
	}
	return fmt.Sprintf("%s's last hook run %s ago, orai %s", h.Role, age(now.Sub(h.At)), h.Orai)
}

// age is a duration in whole minutes, hours or days.
func age(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%dm", max(1, int(d.Minutes())))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	}
	return fmt.Sprintf("%dd", int(d.Hours()/24))
}

// hookProbeTimeout bounds one probe, the app-server start included (AMQ uses the same).
const hookProbeTimeout = 5 * time.Second

// CodexHookTrust asks Codex's app-server, started as a role's Codex starts its own (the
// same hook override, read-only, no approvals), for hooks/list in dir and returns the
// trustStatus of Orai's hook: trusted, managed, untrusted or modified. An error, a late
// answer or a list without Orai's hook proves nothing. Tests replace it.
var CodexHookTrust = func(dir string) (string, error) {
	binary, err := exec.LookPath("codex")
	if err != nil {
		return "", errors.New("codex is not on PATH")
	}
	ctx, cancel := context.WithTimeout(context.Background(), hookProbeTimeout)
	defer cancel()
	// The hook comes from the project's .codex/config.toml, as the role's Codex reads it.
	cmd := exec.CommandContext(ctx, binary, "-s", "read-only", "-a", "never", "app-server")
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	defer func() {
		stdin.Close()
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
	}()
	for _, request := range []map[string]any{
		{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{
			"clientInfo": map[string]any{"name": "orai", "version": version.String()}, "capabilities": map[string]any{"experimentalApi": true}}},
		{"jsonrpc": "2.0", "method": "initialized"},
		{"jsonrpc": "2.0", "id": 2, "method": "hooks/list", "params": map[string]any{"cwds": []string{dir}}},
	} {
		line, _ := json.Marshal(request)
		if _, err := stdin.Write(append(line, '\n')); err != nil {
			return "", fmt.Errorf("codex app-server: %w", err)
		}
	}
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		var reply struct {
			ID     *int            `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(scanner.Bytes(), &reply) != nil || reply.ID == nil {
			continue
		}
		if reply.Error != nil {
			return "", fmt.Errorf("codex app-server: request %d: %s", *reply.ID, reply.Error)
		}
		if *reply.ID == 2 {
			return oraiHookStatus(reply.Result, dir)
		}
	}
	if ctx.Err() != nil {
		return "", fmt.Errorf("codex app-server did not answer within %s", hookProbeTimeout)
	}
	return "", errors.New("codex app-server did not answer hooks/list")
}

// oraiHookStatus reads Orai's hook out of a hooks/list result: the entry for dir, or the
// only entry, and in it the SessionStart hook whose command is Orai's. Other hooks do
// not change the answer.
func oraiHookStatus(result []byte, dir string) (string, error) {
	var list struct {
		Data []struct {
			Cwd   string `json:"cwd"`
			Hooks []struct {
				EventName   string `json:"eventName"`
				Command     string `json:"command"`
				TrustStatus string `json:"trustStatus"`
			} `json:"hooks"`
		} `json:"data"`
	}
	if err := json.Unmarshal(result, &list); err != nil {
		return "", fmt.Errorf("cannot read the hooks/list result: %w", err)
	}
	at := -1
	for i, entry := range list.Data {
		if entry.Cwd == dir {
			at = i
		}
	}
	if at < 0 && len(list.Data) == 1 {
		at = 0
	}
	if at < 0 {
		return "", errors.New("hooks/list has no entry for this folder")
	}
	for _, hook := range list.Data[at].Hooks {
		if hook.EventName == "sessionStart" && hook.Command == hookCommand {
			switch hook.TrustStatus {
			case "trusted", "managed", "untrusted", "modified":
				return hook.TrustStatus, nil
			}
			return "", fmt.Errorf("unknown trustStatus %q", hook.TrustStatus)
		}
	}
	return "", errors.New("hooks/list does not list Orai's hook (has a Codex role run since 0.12.0, which writes it to .codex/config.toml? is the project trusted in Codex?)")
}

// hookTrustCheck is doctor's view of Codex's trust in Orai's hook. The hook command is
// the same for every role and project, so one probe answers for all Codex roles. Only a
// Codex role that ran on this computer is probed (the app-server starts as that role's
// Codex would); the last recorded hook run is shown either way.
func hookTrustCheck(p *project.Project) (doctor.Check, bool) {
	var ran, latest HookRun
	probeDir := ""
	for _, name := range p.Config.RoleNames() {
		role := p.Config.Roles[name]
		if role.Provider != "codex" {
			continue
		}
		if latest.Role == "" {
			latest.Role = name
		}
		if run := lastHookRun(p, name); run.Valid && (!ran.Valid || run.At.After(ran.At)) {
			ran = run
		}
		if probeDir == "" {
			if saved, _ := state.ReadJSON(p.RoleFiles(name).State()); saved != nil {
				if cwd, err := RoleWorktree(p, role); err == nil {
					probeDir = cwd
				}
			}
		}
	}
	if latest.Role == "" {
		return doctor.Check{}, false
	}
	if !ran.Valid {
		ran = latest
	}
	now := time.Now()
	detail := map[string]any{}
	if ran.Valid {
		detail["last_hook_run"] = map[string]any{"role": ran.Role, "at": ran.At.UTC().Format(time.RFC3339), "orai": ran.Orai}
	}
	const next = "Next time you open a Codex role, trust Orai's SessionStart hook in /hooks"
	if probeDir == "" {
		return doctor.New("hook.codex", doctor.NotChecked,
			"Codex hook trust not checked: no Codex role has run on this computer ("+ran.text(now)+")", "").WithDetail(detail), true
	}
	if dir, err := resolvedDir(probeDir); err == nil {
		probeDir = dir
	}
	status, err := CodexHookTrust(probeDir)
	detail["trust_status"] = status
	switch {
	case err != nil:
		detail["trust_status"] = "unknown"
		return doctor.New("hook.codex", doctor.NotChecked,
			"Codex hook trust unknown: "+err.Error()+" ("+ran.text(now)+")",
			"A recorded hook run only shows the hook ran then. To check, open /hooks in a Codex role").WithDetail(detail), true
	case status == "untrusted" || status == "modified":
		return doctor.New("hook.codex", doctor.Degraded,
			"Codex does not trust Orai's SessionStart hook ("+status+"): until it does, Codex roles record no conversation and get no notifications ("+ran.text(now)+")",
			next).WithDetail(detail), true
	}
	return doctor.New("hook.codex", doctor.Healthy,
		"Codex trusts Orai's SessionStart hook ("+status+"; "+ran.text(now)+")", "").WithDetail(detail), true
}

// resolvedDir is dir with symbolic links resolved, as Codex reports a cwd.
func resolvedDir(dir string) (string, error) {
	return filepath.EvalSymlinks(dir)
}
