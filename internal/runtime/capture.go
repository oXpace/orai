package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

// hookCommand is the SessionStart hook every role of every project gets. It names no
// binary path, version or project, so Codex's trust in it (keyed by the command) lasts
// across upgrades and projects; the project comes from ORAI_PROJECT and the identity
// from the run nonce. Without an orai on PATH (mid-upgrade, say) it succeeds silently.
const hookCommand = "command -v orai >/dev/null 2>&1 || exit 0; exec orai _capture"

// HookCommand is the hook command for a project's roles: the same for all of them.
func HookCommand(*project.Project) string { return hookCommand }

// hookVersion is what `orai version` prints for the orai at path, run in dir as the
// hook would be; "" when it cannot tell within a few seconds.
var hookVersion = func(path, dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "version")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// hookBinary finds the orai the hook command will run, on PATH as the provider inherits
// it; "" when there is none. The path is not resolved: it may be a version manager's
// shim, which only reaches orai when run under its own name.
var hookBinary = func() string {
	path, err := exec.LookPath("orai")
	if err != nil {
		return ""
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return path // unresolved: a shim must be run as itself to reach orai
}

// sameFile reports whether two paths name the same file once links are resolved.
func sameFile(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	return a == b
}

// Capture is the SessionStart hook: bind the provider's conversation ID to this run only.
// Within a run only /clear may replace that ID.
func Capture(p *project.Project, in io.Reader, out io.Writer) error {
	err := capture(p, in, out)
	var refused *refusedCapture
	if errors.As(err, &refused) {
		recordRefusal(p.RoleFiles(os.Getenv("ORAI_ROLE")), os.Getenv("ORAI_RUN_NONCE"), err, time.Now())
	}
	return err
}

// refusedCapture is a SessionStart hook whose conversation was not taken as the role's.
type refusedCapture struct{ reason string }

func (r *refusedCapture) Error() string { return r.reason }

func refuseCapture(reason string) error { return &refusedCapture{reason} }

func capture(p *project.Project, in io.Reader, out io.Writer) error {
	roleName, nonce := os.Getenv("ORAI_ROLE"), os.Getenv("ORAI_RUN_NONCE")
	if roleName == "" || nonce == "" {
		return nil
	}
	var event map[string]any
	if err := json.NewDecoder(in).Decode(&event); err != nil {
		return fmt.Errorf("hook input: %w", err)
	}
	// Provider hooks also run inside subagents (Claude Code marks them with agent_id); they
	// are not the role's conversation.
	if str(event, "agent_id") != "" {
		return nil
	}
	switch str(event, "hook_event_name") {
	case "Interrupt", "StopFailure", "Stop":
		if recordTurn(p.RoleFiles(roleName), nonce, event) && str(event, "hook_event_name") == "Stop" {
			remindUnanswered(p, roleName, event, out)
		}
		return nil
	case "SessionStart":
	default:
		return nil
	}
	role, ok := p.Config.Roles[roleName]
	if !ok {
		return fmt.Errorf("role %q is not configured in %s", roleName, p.ConfigPath())
	}
	sid, err := CanonicalUUID(str(event, "session_id"))
	if err != nil {
		return refuseCapture(err.Error())
	}
	files := p.RoleFiles(roleName)
	current, err := state.ReadJSON(files.State())
	if err != nil {
		return err
	}
	if current == nil {
		current = map[string]any{}
	}
	if str(current, "nonce") != nonce || (str(current, "status") != "starting" && str(current, "status") != "running") {
		return refuseCapture("stale launch hook; refusing identity capture")
	}
	// The hook runs the orai on PATH, so an upgrade shows here first (#126).
	_ = AnnounceRules(p)
	if role.Provider == "claude" {
		writeClaudeEnv(os.Getenv("CLAUDE_ENV_FILE"))
	}
	saved := str(current, "session_id")
	// The hook's cwd follows the session's `cd`; once the ID is recorded, nonce and ID
	// identify compact and resume, so only a first or replacing capture checks the folder.
	if saved != sid && !insidePath(str(event, "cwd"), str(current, "cwd")) {
		return refuseCapture("session cwd does not match the role worktree")
	}
	cleared := str(event, "source") == "clear"
	if saved != "" && saved != sid {
		if !cleared {
			return refuseCapture("unexpected conversation identity; use --fresh explicitly")
		}
		// Without a path the new ID would keep the old conversation's transcript.
		if str(event, "transcript_path") == "" {
			return refuseCapture("clear hook has no transcript path; refusing to replace the identity")
		}
		if err := files.Archive(current); err != nil {
			return err
		}
	}
	// The same conversation keeps its transcript; Codex gives subagent hooks the parent's ID.
	replaced := saved != sid || str(current, "transcript") == ""
	current["session_id"] = sid
	if transcript := str(event, "transcript_path"); transcript != "" && replaced {
		current["transcript"] = transcript
	}
	current["status"] = "running"
	current["captured_at"] = float64(time.Now().UnixNano()) / 1e9
	if err := state.WriteJSON(files.State(), current); err != nil {
		return err
	}
	recordHookRun(files, role.Provider, time.Now())
	restored := sourceContext(p, role, str(event, "source"))
	if restored == "" {
		return nil // the prompt Orai started this session with carries it
	}
	data, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "SessionStart", "additionalContext": restored}})
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// recordTurn keeps how the role's last turn was cut (Interrupt, StopFailure) and clears
// it when a later turn ends normally (Stop). Only the current run's recorded session
// counts; anything else is ignored without an error, as Claude would show one at every
// turn end. It reports whether the event counted.
func recordTurn(files state.RoleFiles, nonce string, event map[string]any) bool {
	current, _ := state.ReadJSON(files.State())
	sid, err := CanonicalUUID(str(event, "session_id"))
	if current == nil || err != nil || str(current, "nonce") != nonce || str(current, "status") != "running" ||
		str(current, "session_id") != sid {
		return false
	}
	name := str(event, "hook_event_name")
	if name == "Stop" {
		_ = os.Remove(files.Turn())
		return true
	}
	cut := map[string]any{"event": name, "session_id": sid, "at": float64(time.Now().Unix())}
	for _, key := range []string{"source", "reason", "via", "error"} {
		if v := str(event, key); v != "" {
			cut[key] = v
		}
	}
	_ = state.WriteJSON(files.Turn(), cut)
	return true
}

// TurnCut is the role's last cut turn, with the hook's values as given.
type TurnCut struct {
	Event  string    `json:"event"`
	At     time.Time `json:"at"`
	Source string    `json:"source,omitempty"`
	Reason string    `json:"reason,omitempty"`
	Via    string    `json:"via,omitempty"`
	Error  string    `json:"error,omitempty"`
}

// turnCut reads the role's cut turn when it is of sessionID.
func turnCut(files state.RoleFiles, sessionID any) *TurnCut {
	value, _ := state.ReadJSON(files.Turn())
	at, ok := value["at"].(float64)
	if !ok || value["session_id"] != sessionID {
		return nil
	}
	return &TurnCut{Event: str(value, "event"), At: time.Unix(int64(at), 0), Source: str(value, "source"),
		Reason: str(value, "reason"), Via: str(value, "via"), Error: str(value, "error")}
}
