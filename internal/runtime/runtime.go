// Package runtime owns the role session lifecycle: launch, exact resume, identity
// capture, notification and status. Orai owns the mailbox; providers own conversations.
// Orai only records which exact conversation belongs to which role and keeps one live
// process per role.
package runtime

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/desktop"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
	"github.com/oXpace/orai/internal/work"
)

// MCPServers returns the per-process MCP entries for a role (wired to the shelf and the
// code graph by the CLI).
var MCPServers = func(*project.Project, config.Role) map[string]map[string]any { return map[string]map[string]any{} }

// Background runs beside a role session until ctx ends (wired by the CLI to keep the
// shelf index in step with the documents). It must not write to the terminal.
var Background = func(context.Context, *project.Project, config.Role) {}

// AutoSyncRole says how a role's host takes part in keeping the shelf index in step
// ("looking", "standing by", "off", or "" where it does not apply); wired by the CLI.
var AutoSyncRole = func(p *project.Project, role string, running bool) string { return "" }

// Executable is the running orai binary, used for hooks and the Claude channel.
var Executable = func() string {
	exe, err := os.Executable()
	if err != nil {
		return "orai"
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}

type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

func NewUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CanonicalUUID validates and normalizes a UUID string.
func CanonicalUUID(s string) (string, error) {
	hex := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", "")
	hex = strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(hex, "urn:uuid:"), "}"), "{")
	if len(hex) != 32 {
		return "", fmt.Errorf("badly formed UUID %q", s)
	}
	for _, c := range hex {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return "", fmt.Errorf("badly formed UUID %q", s)
		}
	}
	return hex[0:8] + "-" + hex[8:12] + "-" + hex[12:16] + "-" + hex[16:20] + "-" + hex[20:32], nil
}

// Kickoff is the prompt a role session starts with: who it is, the inbox at a glance,
// and the one instruction to follow the Orai skill's "세션 시작" section. The commands
// and their options live in the skill, not here (#118, user 2026-12-13). `$orai` names
// the skill explicitly: Codex loads a mentioned skill's body, and Claude is pointed at it.
//
// A new conversation also gets the project folder (the one absolute path) and the role
// guide's path, which the skill cannot know.
func Kickoff(p *project.Project, role config.Role, resumed bool) string {
	if resumed {
		return sessionText(p, role, "Orai 역할 세션 재개", false)
	}
	return sessionText(p, role, "Orai 역할 세션", true)
}

// sessionText is a session's opening: the title, (for a new conversation) where things
// are, the inbox line, a drifted guide, and the pointer at the skill.
func sessionText(p *project.Project, role config.Role, title string, fresh bool) string {
	lines := []string{fmt.Sprintf("%s · %s · %s", title, role.Name, p.Name())}
	if fresh {
		where := "프로젝트 폴더 " + p.Root
		if role.Guide != "" {
			where += " · 역할 지침 " + role.Guide
		}
		lines = append(lines, where, roleFacts(p, role))
	}
	lines = append(lines, inboxLine(p, role.Name, fresh))
	if note := guideNote(p, role); note != "" {
		lines = append(lines, note)
	}
	lines = append(lines, "`$orai` 스킬의 \"세션 시작\"을 따른다.")
	return strings.Join(lines, "\n") + "\n"
}

// roleFacts is what a role must know about the project's roles; Orai writes it here
// instead of into role guides, which are the project's (2026-12-13 decision A).
func roleFacts(p *project.Project, role config.Role) string {
	line := "역할 " + role.Name + "(" + role.Provider + ")"
	var others []string
	for _, name := range p.Config.RoleNames() {
		if name != role.Name {
			others = append(others, name+"("+p.Config.Roles[name].Provider+")")
		}
	}
	if len(others) > 0 {
		line += " · 다른 역할 " + strings.Join(others, ", ")
	}
	if p.Config.Leader != "" {
		line += " · 리더 " + p.Config.Leader + " (정하기 어려운 것은 `decision`)"
	}
	return line
}

// inboxLine is the role's inbox at a glance: unread messages, owed requests (and how
// many are past the requester's deadline), open handoffs (a new conversation only). It
// never receives anything; a count it cannot tell is said, not read as none.
func inboxLine(p *project.Project, role string, handoffs bool) string {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return "받은편지함: 아직 없음"
	}
	var parts []string
	if ids, err := root.Pending(role); err != nil {
		parts = append(parts, "새 메시지 확인 못 함")
	} else if len(ids) > 0 {
		parts = append(parts, fmt.Sprintf("새 메시지 %d", len(ids)))
	}
	if owed, late, err := owedCount(p, role); err != nil {
		parts = append(parts, "답할 요청 확인 못 함")
	} else if owed > 0 {
		part := fmt.Sprintf("답할 요청 %d", owed)
		if late > 0 {
			part += fmt.Sprintf(" (시한 지남 %d)", late)
		}
		parts = append(parts, part)
	}
	if handoffs {
		if open, err := work.OpenHandoffs(root, role); err != nil {
			parts = append(parts, "인계 확인 못 함")
		} else if len(open) > 0 {
			parts = append(parts, fmt.Sprintf("인계 %d", len(open)))
		}
	}
	if len(parts) == 0 {
		return "받은편지함: 비어 있음"
	}
	return "받은편지함: " + strings.Join(parts, " · ")
}

// GuidanceStale reports whether the generated guidance (AGENTS.md block, skill, role
// guide blocks) differs from what this Orai writes. A variable for tests.
var GuidanceStale = func(p *project.Project) bool {
	return scaffold.Diagnose(p.Root).Status != doctor.Healthy
}

const staleGuidance = "지침이 이 Orai 버전과 다름 → orai setup (생성한 부분만 고친다)"

// RecoveryContext is what the SessionStart hook adds after a compaction, which dropped
// most of the conversation: who the role is, where, and the inbox at a glance. A start
// or resume adds nothing: the prompt carries it (sourceContext).
func RecoveryContext(p *project.Project, role config.Role) string {
	where := "프로젝트 폴더 " + p.Root
	if role.Guide != "" {
		where += " · 역할 지침 " + role.Guide
	}
	lines := []string{fmt.Sprintf("Orai 역할 세션 · %s · %s", role.Name, p.Name()), where, inboxLine(p, role.Name, false)}
	if note := guideNote(p, role); note != "" {
		lines = append(lines, note)
	}
	return strings.Join(lines, "\n") + "\n"
}

// sourceContext is the SessionStart context for a hook source: none for startup and
// resume (the prompt Orai started the session with carries it), the recovery context
// after compact, a new conversation's after clear.
func sourceContext(p *project.Project, role config.Role, source string) string {
	switch source {
	case "compact":
		return RecoveryContext(p, role)
	case "clear":
		return ClearContext(p, role)
	}
	return ""
}

// owedCount counts the requests the role received and has not closed (orai inbox
// --open's judgment, this computer's marks included) and how many of them are past the
// requester's follow-up deadline (AMQ's owed clock, #2077, #2338). It receives nothing.
func owedCount(p *project.Project, role string) (owed, late int, err error) {
	counts, err := openRequests(p, role)
	if err != nil {
		return 0, 0, err
	}
	return counts.ReviewRequest + counts.Question + counts.Todo, counts.Late, nil
}

// OpenRequests are the requests a role received and has not closed, by kind, and how
// many of them are past the requester's follow-up deadline.
type OpenRequests struct {
	ReviewRequest int `json:"review_request"`
	Question      int `json:"question"`
	Todo          int `json:"todo"`
	Late          int `json:"late"`
}

// openRequests counts as orai inbox --open does for the role (received only, this
// computer's close marks included). It reads headers and receives nothing; a mailbox not
// created yet owes nothing.
func openRequests(p *project.Project, role string) (OpenRequests, error) {
	var counts OpenRequests
	root := mail.Root(p.MailRoot())
	closed, err := work.LoadClosed(filepath.Join(p.StateDir(), "open-requests", role+".json"))
	if err != nil {
		return counts, err
	}
	if !root.Initialized() {
		return counts, nil
	}
	open, err := work.Open(root, role, false, work.Marks{Closed: closed})
	if err != nil {
		return counts, err
	}
	now := Now()
	for _, r := range open {
		switch r.Kind {
		case "review_request":
			counts.ReviewRequest++
		case "question":
			counts.Question++
		case "todo":
			counts.Todo++
		}
		if due, ok := work.FollowUpDue(root, r.With, r.ID); ok && now.After(due) {
			counts.Late++
		}
	}
	return counts, nil
}

// Now is the clock of the session contexts; tests replace it.
var Now = time.Now

// ClearContext is the context after /clear, which dropped the whole conversation: what a
// new conversation gets.
func ClearContext(p *project.Project, role config.Role) string {
	return sessionText(p, role, "Orai 역할 세션 (clear 뒤)", true)
}

// ShellQuote quotes a word for POSIX shells (hook commands run through a shell).
func ShellQuote(word string) string {
	if word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./-_") == "" {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'"'"'`) + "'"
}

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

func str(m map[string]any, key string) string {
	value, _ := m[key].(string)
	return value
}

// Capture is the SessionStart hook: bind the provider's conversation ID to this run only.
// Within a run only /clear may replace that ID.
func Capture(p *project.Project, in io.Reader, out io.Writer) error {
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
		recordTurn(p.RoleFiles(roleName), nonce, event)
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
		return err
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
		return errors.New("stale launch hook; refusing identity capture")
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
		return errors.New("session cwd does not match the role worktree")
	}
	cleared := str(event, "source") == "clear"
	if saved != "" && saved != sid {
		if !cleared {
			return errors.New("unexpected conversation identity; use --fresh explicitly")
		}
		// Without a path the new ID would keep the old conversation's transcript.
		if str(event, "transcript_path") == "" {
			return errors.New("clear hook has no transcript path; refusing to replace the identity")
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
// turn end.
func recordTurn(files state.RoleFiles, nonce string, event map[string]any) {
	current, _ := state.ReadJSON(files.State())
	sid, err := CanonicalUUID(str(event, "session_id"))
	if current == nil || err != nil || str(current, "nonce") != nonce || str(current, "status") != "running" ||
		str(current, "session_id") != sid {
		return
	}
	name := str(event, "hook_event_name")
	if name == "Stop" {
		_ = os.Remove(files.Turn())
		return
	}
	cut := map[string]any{"event": name, "session_id": sid, "at": float64(time.Now().Unix())}
	for _, key := range []string{"source", "reason", "via", "error"} {
		if v := str(event, key); v != "" {
			cut[key] = v
		}
	}
	_ = state.WriteJSON(files.Turn(), cut)
}

// TurnCut is the role's last cut Claude turn, with the hook's values as given.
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

// RoleIdentity is the fixed identity of the role session this process runs in, or "".
func RoleIdentity() (string, error) {
	role := os.Getenv("ORAI_ROLE")
	if role == "" {
		return "", nil
	}
	if !config.NamePattern.MatchString(role) {
		return "", errors.New("invalid ORAI_ROLE; reconnect the role")
	}
	if os.Getenv("ORAI_PROJECT") == "" || os.Getenv("ORAI_SESSION") == "" ||
		(os.Getenv("AM_ME") != "" && os.Getenv("AM_ME") != role) {
		return "", errors.New("incomplete Orai messaging environment; reconnect the role")
	}
	return role, nil
}

// foreign context inherited from another project's shell must never reach a role.
func childEnv(p *project.Project, role config.Role, nonce string) []string {
	var env []string
	spec, graph := openspec.Env(p.Config.OpenSpec), codegraph.Env(p.Config.Codegraph)
	extra := append(append([]string{}, spec...), graph...)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "AM_") || strings.HasPrefix(kv, "AMQ_GLOBAL_ROOT=") || strings.HasPrefix(kv, "ORAI_") {
			continue
		}
		if len(spec) > 0 && strings.HasPrefix(kv, "OPENSPEC_TELEMETRY=") {
			continue
		}
		if len(graph) > 0 && strings.HasPrefix(kv, codegraph.TelemetryVar+"=") {
			continue
		}
		env = append(env, kv)
	}
	root := p.MailRoot()
	env = append(env,
		"ORAI_ROLE="+role.Name, "ORAI_RUN_NONCE="+nonce, "ORAI_STATE_DIR="+p.RolesDir(), "ORAI_PROJECT="+p.Root,
		"ORAI_SESSION="+p.Config.Session, "ORAI_MAIL_ROOT="+root,
		// The mailbox is AMQ-compatible; these let `amq` itself work inside a role session.
		"AM_ROOT="+root, "AM_BASE_ROOT="+filepath.Dir(root), "AM_ME="+role.Name, "AM_SESSION="+p.Config.Session)
	// OpenSpec's and CodeGraph's usage reporting stay off in a role session unless the
	// project turned them on.
	return append(env, extra...)
}

// roleEnv gives a role session its mise environment: MISE_ENV names the user's own
// environments and then the role, and the values `mise env --json` gives in the role's
// worktree are laid over env. Orai's identity variables stay as childEnv set them. A
// failure (untrusted config, mise missing) starts the role anyway with a warning.
func roleEnv(p *project.Project, role config.Role, cwd string, env []string) ([]string, string) {
	if !roleenv.Available() {
		return env, ""
	}
	caller := ""
	var out []string
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "MISE_ENV="); ok {
			caller = v
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "MISE_ENV="+roleenv.MiseEnv(caller, p.Config.RoleNames(), role.Name))
	values, err := roleenv.Resolve(cwd, out)
	if err != nil {
		return out, "역할 mise 환경을 읽지 못함 → orai doctor (" + strings.ReplaceAll(err.Error(), "\n", " ") + ")"
	}
	return roleenv.Merge(out, values), ""
}

// claudeEnvLine is what the SessionStart hook adds to CLAUDE_ENV_FILE: Claude Code
// sources it before each Bash command, so the role's mise environment follows `cd` as it
// does in a person's shell (the line mise documents for Claude Code).
const claudeEnvLine = `eval "$(mise hook-env -s bash)"`

// writeClaudeEnv adds claudeEnvLine to the file Claude Code names, once.
func writeClaudeEnv(path string) {
	if path == "" || !roleenv.Available() {
		return
	}
	if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), claudeEnvLine) {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, claudeEnvLine)
}

func interactive() bool {
	info, err := os.Stdin.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func findRole(p *project.Project, name string) (config.Role, error) {
	if role, ok := p.Config.Roles[name]; ok {
		return role, nil
	}
	known := strings.Join(p.Config.RoleNames(), ", ")
	if known == "" {
		known = "none"
	}
	return config.Role{}, &UsageError{fmt.Sprintf("unknown role %q (configured: %s)", name, known)}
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
	env, envWarning := roleEnv(p, role, cwd, childEnv(p, role, nonce))
	screen := newView(notices, quiet)
	pending, _ := pendingCount(root, role.Name)
	screen.started(p, role, savedID, pending, added)
	if GuidanceStale(p) {
		screen.warn(staleGuidance)
	}
	for _, note := range configNotes {
		screen.warn(note)
	}
	if envWarning != "" {
		screen.warn(envWarning)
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
				Sender:  func(id string) string { return root.Sender(config.UserHandle, id) },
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
	go func() {
		for sig := range signals {
			if sig != syscall.SIGINT { // the terminal already delivers SIGINT to the child
				_ = cmd.Process.Signal(syscall.SIGTERM)
			}
		}
	}()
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

type RoleStatus struct {
	Role     string `json:"role"`
	Provider string `json:"provider"`
	// The settings in effect, and which of them orai.local.toml set ("." = the whole role).
	Worktree string   `json:"worktree"`
	Model    string   `json:"model,omitempty"`
	Effort   string   `json:"effort,omitempty"`
	Local    []string `json:"local,omitempty"`
	Running  bool     `json:"running"`
	// Suspended is a running role whose session process is stopped (Ctrl+Z in its
	// terminal): it holds the role but answers nothing and no notification lands.
	Suspended     bool   `json:"suspended,omitempty"`
	SessionID     any    `json:"session_id"`
	DeliveryReady bool   `json:"delivery_ready"`
	LastError     any    `json:"last_error"`
	Pending       *int   `json:"pending,omitempty"`
	MailError     string `json:"mail_error,omitempty"`
	// AutoSync is how this role's host takes part in keeping the QMD index in step:
	// "looking", "standing by", "off"; absent where QMD is not used.
	AutoSync string `json:"autosync,omitempty"`
	// Changes are the OpenSpec changes in progress in the role's worktree, as OpenSpec
	// counts their tasks there; absent where OpenSpec is not used. ChangesError says why
	// they could not be read (never shown as an empty list).
	Changes      *[]openspec.Change `json:"changes,omitempty"`
	ChangesError string             `json:"changes_error,omitempty"`
	// NotifiedPending counts the unread messages this run's notifier announced, and
	// OldestNotifiedAt is when the oldest of them was first announced (Unix seconds).
	// That Orai sent a notification says nothing about whether the conversation showed
	// or handled it. StandbyChannels are the role's other live Claude channels, waiting
	// for the one that notifies; while any is alive delivery_ready is false.
	// LastHookRun is when the SessionStart hook last captured this role (Codex roles).
	LastHookRun *time.Time `json:"last_hook_run,omitempty"`
	// Guide compares the role's guide with its tracking branch (absent without a guide).
	Guide            *GuideDrift `json:"guide,omitempty"`
	NotifiedPending  int         `json:"notified_pending,omitempty"`
	OldestNotifiedAt float64     `json:"oldest_notified_at,omitempty"`
	StandbyChannels  []int       `json:"standby_channels,omitempty"`
	// OpenRequests are the requests the role received and has not closed (orai inbox
	// --open); absent when they could not be counted, with OpenRequestsError saying why.
	OpenRequests      *OpenRequests `json:"open_requests,omitempty"`
	OpenRequestsError string        `json:"open_requests_error,omitempty"`
	// TurnCut is how the current session's last turn was cut (Claude roles; absent once a
	// later turn ends normally).
	TurnCut *TurnCut `json:"turn_cut,omitempty"`

	// Whether the delivery record, and so LastError, is of the current run. Not in the JSON.
	deliveryOfThisRun bool
}

// ProcessStopped reports whether pid is stopped by a signal (state T in ps), such as a
// session suspended with Ctrl+Z. Unknown or vanished processes are not stopped.
var ProcessStopped = func(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "T")
}

func Status(p *project.Project, out io.Writer) error {
	result := []RoleStatus{}
	work := progressCache{}
	for _, name := range p.Config.RoleNames() {
		result = append(result, roleStatus(p, p.Config.Roles[name], work))
	}
	data, _ := json.MarshalIndent(result, "", "  ")
	_, err := fmt.Fprintln(out, string(data))
	return err
}

// StatusOf prints one role's status as Status does, in a one-entry list.
func StatusOf(p *project.Project, name string, out io.Writer) error {
	role, err := findRole(p, name)
	if err != nil {
		return err
	}
	data, _ := json.MarshalIndent([]RoleStatus{roleStatus(p, role, progressCache{})}, "", "  ")
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// progressCache keeps one `openspec list` result per worktree for a status run, so
// roles sharing a folder run it once.
type progressCache map[string]progress

type progress struct {
	changes []openspec.Change
	ok      bool
	err     error
}

func (c progressCache) of(p *project.Project, role config.Role) progress {
	if c == nil {
		return progress{}
	}
	dir := filepath.Join(p.Root, role.Worktree)
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	if got, seen := c[dir]; seen {
		return got
	}
	var got progress
	got.changes, got.ok, got.err = openspec.Progress(p.Config.OpenSpec, dir)
	if c != nil {
		c[dir] = got
	}
	return got
}

func roleStatus(p *project.Project, role config.Role, work progressCache) RoleStatus {
	name := role.Name
	files := p.RoleFiles(name)
	current, _ := state.ReadJSON(files.State())
	delivery, _ := state.ReadJSON(files.Delivery(role.Provider))
	active := state.Locked(files)
	item := RoleStatus{Role: name, Provider: role.Provider, Running: active, SessionID: current["session_id"], AutoSync: AutoSyncRole(p, name, active),
		Worktree: role.Worktree, Model: role.Model, Effort: role.Effort, Local: p.Config.LocalUnder("roles." + name)}
	item.DeliveryReady = active && current["captured_at"] != nil && delivery["nonce"] == current["nonce"] &&
		delivery["ready"] == true
	if active {
		item.LastError = delivery["last_error"]
		item.deliveryOfThisRun = delivery["nonce"] == current["nonce"]
	}
	root := mail.Root(p.MailRoot())
	pending, err := pendingCount(root, name)
	if err != nil {
		item.MailError = err.Error()
	}
	item.Pending = pending
	// A nil cache (doctor) needs only the delivery state, not the whole mailbox.
	if work != nil {
		if counts, err := openRequests(p, name); err != nil {
			item.OpenRequestsError = err.Error()
		} else {
			item.OpenRequests = &counts
		}
	}
	if active && item.deliveryOfThisRun && root.Initialized() {
		notified, _ := delivery["notified"].(map[string]any)
		if ids, err := root.Pending(name); err == nil && len(notified) > 0 {
			for _, id := range ids {
				if at, ok := notified[id].(float64); ok {
					item.NotifiedPending++
					if item.OldestNotifiedAt == 0 || at < item.OldestNotifiedAt {
						item.OldestNotifiedAt = at
					}
				}
			}
		}
	}
	if active {
		if pid, ok := current["owner_pid"].(float64); ok && pid > 0 && ProcessStopped(int(pid)) {
			item.Suspended, item.DeliveryReady = true, false
		}
	}
	if active && role.Provider == "claude" {
		item.TurnCut = turnCut(files, current["session_id"])
		item.StandbyChannels = standbyChannels(files)
		if len(item.StandbyChannels) > 0 {
			item.DeliveryReady = false
		}
	}
	if run := lastHookRun(p, name); run.Valid && role.Provider == "codex" {
		item.LastHookRun = &run.At
	}
	if role.Guide != "" && work != nil {
		d := guideDrift(p.Root, role.Guide)
		item.Guide = &d
	}
	// A nil cache leaves OpenSpec out (doctor needs only the delivery state).
	if got := work.of(p, role); work != nil && got.ok {
		if got.err != nil {
			item.ChangesError = got.err.Error()
		} else {
			changes := got.changes
			item.Changes = &changes
		}
	}
	return item
}

// channelProcess reports whether pid is a live `orai _channel` (a pid in the standby
// file may since have been reused by another program); tests replace it.
var channelProcess = func(pid int) bool {
	if pid <= 0 {
		return false
	}
	out, err := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.Contains(string(out), "_channel")
}

// standbyChannels lists the live Claude channels of the role that wait for the channel
// lock, sorted by pid.
func standbyChannels(files state.RoleFiles) []int {
	entries, _ := state.ReadJSON(files.ChannelStandby())
	seen := map[int]bool{}
	var pids []int
	for _, raw := range entries {
		entry, _ := raw.(map[string]any)
		number, _ := entry["pid"].(float64)
		pid := int(number)
		if seen[pid] || !channelProcess(pid) {
			continue
		}
		seen[pid] = true
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}

// pendingCount is nil when the mailbox cannot be read; one not created yet has none.
func pendingCount(root mail.Root, name string) (*int, error) {
	count := 0
	if root.Initialized() {
		ids, err := root.Pending(name)
		if err != nil {
			return nil, err
		}
		count = len(ids)
	}
	return &count, nil
}

// Running reports whether the role's session runs now (its lock is held by a run).
func Running(p *project.Project, name string) bool { return state.Locked(p.RoleFiles(name)) }
