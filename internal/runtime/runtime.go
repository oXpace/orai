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

// guideStart reports what the role's guide says about opening a session: whether it has
// a "세션 시작" section at all, and whether it tells a Claude role to call
// channel_ready. Without that call no notification arrives, so a guide that lacks it
// (written by hand, or for another provider) is not relied on for it.
func guideStart(p *project.Project, role config.Role) (section, channel bool) {
	if role.Guide == "" {
		return false, false
	}
	data, err := os.ReadFile(filepath.Join(p.Root, role.Guide))
	if err != nil {
		return false, false
	}
	text := string(data)
	return strings.Contains(text, scaffold.StartHeading), strings.Contains(text, "channel_ready")
}

// Kickoff is the prompt a role session starts with: who it is, the facts that need
// action (handoffs, owed requests, a drifted guide) and the start commands. Working rules
// live in the documents it names, which a role reads every session; the prompt neither
// repeats nor explains them.
//
// A new conversation gets the project folder (the one absolute path; every other path is
// relative to it) and the documents to read. A reopened one already has them.
func Kickoff(p *project.Project, role config.Role, resumed bool) string {
	if resumed {
		lines := []string{fmt.Sprintf("Orai 역할 세션 재개 · %s · %s", role.Name, p.Name())}
		lines = append(lines, facts(p, role, false, false)...)
		return finish(lines, startSteps(p, role, false))
	}
	return newConversation(p, role, "Orai 역할 세션")
}

// newConversation is what a conversation that knows nothing yet gets: a new session's
// prompt, and the context after /clear.
func newConversation(p *project.Project, role config.Role, title string) string {
	docs := []string{"AGENTS.md"}
	if role.Guide != "" {
		docs = append(docs, role.Guide)
	}
	docs = append(docs, ".agents/skills/orai/SKILL.md")
	lines := []string{
		fmt.Sprintf("%s · %s · %s", title, role.Name, p.Name()),
		"프로젝트 폴더: " + p.Root + " (경로 기준)",
		"지침: " + strings.Join(docs, " · "),
	}
	lines = append(lines, facts(p, role, true, false)...)
	return finish(lines, startSteps(p, role, true))
}

// startSteps are the commands a session starts with. What only some roles need (a
// Claude role's channel_ready) is the guide's "세션 시작" section when it has one.
func startSteps(p *project.Project, role config.Role, read bool) []string {
	var steps []string
	if read {
		steps = append(steps, "지침을 읽는다")
	}
	section, channel := guideStart(p, role)
	if section {
		steps = append(steps, "역할 지침의 \"세션 시작\"")
	}
	if role.Provider == "claude" && !(section && channel) {
		steps = append(steps, "orai MCP `channel_ready`")
	}
	return append(steps, "`orai inbox`")
}

// facts are the lines that need action, each with its command: the role's open handoffs
// (a new conversation only), owed requests, unread mail (pending: in a context that has
// no `orai inbox` step) and a drifted guide.
func facts(p *project.Project, role config.Role, handoffs, pending bool) []string {
	var lines []string
	for _, line := range []string{
		map[bool]string{true: handoffNote(p, role.Name), false: ""}[handoffs],
		owedNote(p, role.Name),
		map[bool]string{true: pendingNote(p, role.Name), false: ""}[pending],
		guideNote(p, role),
	} {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// finish joins lines and numbers the steps after a blank line.
func finish(lines, steps []string) string {
	if len(steps) > 0 {
		lines = append(lines, "")
	}
	for i, step := range steps {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, step))
	}
	return strings.Join(lines, "\n") + "\n"
}

// GuidanceStale reports whether the generated guidance (AGENTS.md block, skill, role
// guide blocks) differs from what this Orai writes. A variable for tests.
var GuidanceStale = func(p *project.Project) bool {
	return scaffold.Diagnose(p.Root).Status != doctor.Healthy
}

const staleGuidance = "지침이 이 Orai 버전과 다름 → orai setup (생성한 부분만 고친다)"

// RecoveryContext is what the SessionStart hook adds after a compaction, which dropped
// most of the conversation: who the role is, where its documents are and the facts that
// need action. A start or resume adds nothing: the prompt carries it (sourceContext).
func RecoveryContext(p *project.Project, role config.Role) string {
	docs := "AGENTS.md"
	if role.Guide != "" {
		docs += " · " + role.Guide
	}
	lines := []string{
		fmt.Sprintf("Orai 역할 세션 · %s · %s", role.Name, p.Name()),
		"프로젝트 폴더: " + p.Root + " (경로 기준) · 지침: " + docs,
	}
	return strings.Join(append(lines, facts(p, role, false, true)...), "\n") + "\n"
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

// owedNote lists the requests the role received and has not closed (orai inbox
// --open's judgment, this computer's marks included), so a resumed or cleared role does
// not forget one it already read: up to owedShown of them, longest waiting first, with
// their age and the requester's follow-up deadline (AMQ 0.210.0, #2077, #2338). It says
// so when it cannot tell instead of reading as none. It receives nothing.
func owedNote(p *project.Project, role string) string {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return ""
	}
	closed, err := work.LoadClosed(filepath.Join(p.StateDir(), "open-requests", role+".json"))
	var open []work.Request
	if err == nil {
		open, err = work.Open(root, role, false, work.Marks{Closed: closed})
	}
	if err != nil {
		return fmt.Sprintf("답할 요청을 확인하지 못함: %v → orai inbox --open", err)
	}
	if len(open) == 0 {
		return ""
	}
	now := Now()
	var items []string
	for _, r := range open[:min(len(open), owedShown)] {
		item := fmt.Sprintf("%s %s←%s %s 전", mail.ShortID(r.ID), r.Kind, r.With, work.FormatAge(now.Sub(idTime(r.ID, r.Created))))
		if due, ok := work.FollowUpDue(root, r.With, r.ID); ok {
			if now.After(due) {
				item += " (시한 " + work.FormatAge(now.Sub(due)) + " 지남)"
			} else {
				item += " (시한 " + work.FormatAge(due.Sub(now)) + " 남음)"
			}
		}
		items = append(items, item)
	}
	if rest := len(open) - owedShown; rest > 0 {
		items = append(items, fmt.Sprintf("외 %d건", rest))
	}
	note := fmt.Sprintf("답할 요청 %d건: %s → orai inbox --open", len(open), strings.Join(items, ", "))
	if len(open) >= 10 {
		note += " · 끝난 옛 요청: orai inbox --close --before 14d --dry-run"
	}
	return note
}

// owedShown is how many owed requests a session context names (AMQ shows five).
const owedShown = 5

// Now is the clock of the session contexts; tests replace it.
var Now = time.Now

// idTime is when a request was sent: the UTC time its ID starts with, else created.
func idTime(id, created string) time.Time {
	if at, err := time.Parse("2006-01-02T15-04-05.000Z", strings.SplitN(id, "_", 2)[0]); err == nil {
		return at
	}
	at, _ := time.Parse(time.RFC3339Nano, created)
	return at
}

// pendingNote counts unread mail without receiving it, so a resumed role knows whether
// to run `orai inbox` first.
func pendingNote(p *project.Project, role string) string {
	ids, err := mail.Root(p.MailRoot()).Pending(role)
	if err != nil || len(ids) == 0 {
		return ""
	}
	return fmt.Sprintf("받지 않은 메시지 %d건 → orai inbox", len(ids))
}

// ClearContext is the context after /clear, which dropped the whole conversation: what a
// new conversation gets.
func ClearContext(p *project.Project, role config.Role) string {
	return newConversation(p, role, "Orai 역할 세션 (clear 뒤)")
}

// handoffNote names the role's open handoff notes for a new conversation (up to
// handoffShown, newest first): work, ID, age and subject, and the command that reads
// them. Never the body, and never for a resumed one (#118).
func handoffNote(p *project.Project, role string) string {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return ""
	}
	open, err := work.OpenHandoffs(root, role)
	if err != nil {
		return fmt.Sprintf("인계를 확인하지 못함: %v → orai handoff --list", err)
	}
	if len(open) == 0 {
		return ""
	}
	now := Now()
	var items []string
	for i := len(open) - 1; i >= 0 && len(items) < handoffShown; i-- {
		h := open[i]
		show := "orai handoff --show"
		if h.Work != "" {
			show += " --work " + h.Work
		}
		items = append(items, fmt.Sprintf("%s %s 전 \"%s\" → %s", mail.ShortID(h.ID),
			work.FormatAge(now.Sub(idTime(h.ID, h.Created))), h.Subject, show))
	}
	if rest := len(open) - len(items); rest > 0 {
		items = append(items, fmt.Sprintf("외 %d건 → orai handoff --list", rest))
	}
	return fmt.Sprintf("인계 %d건: %s", len(open), strings.Join(items, "; "))
}

// handoffShown is how many handoff notes a new session is told about.
const handoffShown = 3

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
	if str(event, "hook_event_name") != "SessionStart" || str(event, "agent_id") != "" {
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
	env := childEnv(p, role, nonce)
	screen := newView(notices, quiet)
	pending, _ := pendingCount(root, role.Name)
	screen.started(p, role, savedID, pending, added)
	if GuidanceStale(p) {
		screen.warn(staleGuidance)
	}
	for _, note := range configNotes {
		screen.warn(note)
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
	cmd.ExtraFiles = []*os.File{lock} // the lock lives as long as the provider does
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
			Passive: func(id string) bool { return root.Passive(role.Name, id) },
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
