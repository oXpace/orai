package runtime

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

const (
	sid      = "ed936671-e8a5-4d6d-a38f-c5bcc152ab10"
	otherSID = "741e3b28-1050-49ce-93d9-847ecf8334c3"
	twoRoles = `schema = 2
session = "orai"

[roles.lead]
provider = "codex"
worktree = "."
guide = "docs/lead.md"
model = "gpt-test"
effort = "medium"

[roles.dev]
provider = "claude"
worktree = "."
guide = "docs/dev.md"
model = "opus"
effort = "high"
`
)

func writeProject(t *testing.T, dir, text string) *project.Project {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "orai.toml"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func clearOraiEnv(t *testing.T) {
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "ORAI_") || strings.HasPrefix(key, "AM_") {
			t.Setenv(key, "")
			os.Unsetenv(key)
		}
	}
}

type fixture struct {
	p     *project.Project
	files state.RoleFiles
}

func newFixture(t *testing.T) fixture {
	clearOraiEnv(t)
	p := writeProject(t, t.TempDir(), twoRoles)
	return fixture{p: p, files: p.RoleFiles("lead")}
}

func (f fixture) state(t *testing.T, changes map[string]any) map[string]any {
	t.Helper()
	value := map[string]any{"provider": "codex", "cwd": f.p.Root, "nonce": "run-one", "status": "starting", "session_id": sid}
	for k, v := range changes {
		if v == nil {
			delete(value, k)
			value[k] = nil
		} else {
			value[k] = v
		}
	}
	if err := state.WriteJSON(f.files.State(), value); err != nil {
		t.Fatal(err)
	}
	stored, _ := state.ReadJSON(f.files.State())
	return stored
}

func (f fixture) event(changes map[string]string) string {
	value := map[string]string{"hook_event_name": "SessionStart", "cwd": f.p.Root, "session_id": sid,
		"transcript_path": filepath.Join(f.p.Root, "transcript.jsonl")}
	for k, v := range changes {
		value[k] = v
	}
	data, _ := json.Marshal(value)
	return string(data)
}

func (f fixture) capture(t *testing.T, event, nonce, role string) (string, error) {
	t.Setenv("ORAI_ROLE", role)
	t.Setenv("ORAI_RUN_NONCE", nonce)
	var out bytes.Buffer
	err := Capture(f.p, strings.NewReader(event), &out)
	return out.String(), err
}

func TestProviderResumeUsesExactIDAndRoleModel(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"lead", "dev"} {
		role := f.p.Config.Roles[name]
		args, _ := ProviderArgs(f.p, role, sid)
		want := "resume"
		if role.Provider == "claude" {
			want = "--resume"
		}
		if args[1] != want || args[2] != sid {
			t.Fatalf("%s resume args %v", name, args[:3])
		}
		if i := index(args, "--model"); i < 0 || args[i+1] != role.Model {
			t.Fatalf("%s model missing", name)
		}
		if index(args, "--last") >= 0 || !strings.Contains(args[len(args)-1], "Orai 역할 세션 재개 · "+name) {
			t.Fatalf("%s must resume exactly with a resume prompt", name)
		}
	}
}

func index(args []string, value string) int {
	for i, a := range args {
		if a == value {
			return i
		}
	}
	return -1
}

func TestModelAndEffortAreOptional(t *testing.T) {
	clearOraiEnv(t)
	p := writeProject(t, t.TempDir(), "schema = 2\n[roles.a]\nprovider = \"codex\"\n[roles.b]\nprovider = \"claude\"\n")
	for _, role := range p.Config.Roles {
		args, _ := ProviderArgs(p, role, "")
		for _, a := range args {
			if a == "--model" || a == "--effort" || strings.HasPrefix(a, "model_reasoning_effort") {
				t.Fatalf("%s has %s without config", role.Name, a)
			}
		}
	}
}

func TestFreshClaudeBindsUUIDAndLoadsTheChannelFromThisBinary(t *testing.T) {
	f := newFixture(t)
	args, bound := ProviderArgs(f.p, f.p.Config.Roles["dev"], "")
	if args[1] != "--session-id" || args[2] != bound {
		t.Fatalf("args %v bound %s", args[:3], bound)
	}
	if _, err := CanonicalUUID(bound); err != nil {
		t.Fatal(err)
	}
	var servers struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	_ = json.Unmarshal([]byte(args[index(args, "--mcp-config")+1]), &servers)
	channel := servers.MCPServers["orai"]
	if channel["command"] != Executable() || channel["args"].([]any)[0] != "_channel" {
		t.Fatalf("channel %v", channel)
	}
	if args[index(args, "--dangerously-load-development-channels")+1] != "server:orai" {
		t.Fatal("channel not enabled")
	}
	if !strings.Contains(args[index(args, "--settings")+1], "SessionStart") {
		t.Fatal("hook missing")
	}
	if _, resumed := ProviderArgs(f.p, f.p.Config.Roles["dev"], sid); resumed != "" {
		t.Fatal("resume must not bind a new id")
	}
}

// Scenario: 두 프로젝트의 hook — the command names no binary path, version or project.
func TestHookCommandIsTheSameForEveryProject(t *testing.T) {
	f := newFixture(t)
	other := writeProject(t, t.TempDir(), twoRoles)
	hook := HookCommand(f.p)
	if hook != HookCommand(other) || hook != "command -v orai >/dev/null 2>&1 || exit 0; exec orai _capture" {
		t.Fatalf("hook %q / %q", hook, HookCommand(other))
	}
	if strings.Contains(hook, f.p.Root) || strings.Contains(hook, Executable()) {
		t.Fatalf("hook names a path: %q", hook)
	}
	if ShellQuote("it's") != `'it'"'"'s'` {
		t.Fatal("quote escaping")
	}
}

// Scenario: 업그레이드 중 실행 파일이 없다
func TestHookCommandSucceedsQuietlyWithoutOrai(t *testing.T) {
	cmd := exec.Command("/bin/sh", "-c", HookCommand(nil))
	cmd.Env = []string{"PATH=" + t.TempDir()}
	cmd.Stdin = strings.NewReader(`{"hook_event_name":"SessionStart"}`)
	out, err := cmd.CombinedOutput()
	if err != nil || len(out) != 0 {
		t.Fatalf("out %q err %v", out, err)
	}
}

func TestInjectedMCPServersReachBothProviders(t *testing.T) {
	f := newFixture(t)
	saved := MCPServers
	defer func() { MCPServers = saved }()
	MCPServers = func(_ *project.Project, role config.Role) map[string]map[string]any {
		provider := role.Provider
		if provider == "codex" {
			return map[string]map[string]any{"shelf-x": {"url": "http://127.0.0.1:18555/mcp"}}
		}
		return map[string]map[string]any{"shelf-x": {"type": "http", "url": "http://127.0.0.1:18555/mcp"}}
	}
	if _, err := WriteCodexConfig(f.p, f.p.Config.Roles["lead"], f.p.Root); err != nil {
		t.Fatal(err)
	}
	codex, _ := os.ReadFile(filepath.Join(f.p.Root, ".codex", "config.toml"))
	if !strings.Contains(string(codex), "[mcp_servers.shelf-x]\nurl = \"http://127.0.0.1:18555/mcp\"") {
		t.Fatalf("codex config %s", codex)
	}
	claude, _ := ProviderArgs(f.p, f.p.Config.Roles["dev"], "")
	if !strings.Contains(claude[index(claude, "--mcp-config")+1], `"shelf-x":{"type":"http"`) {
		t.Fatal("claude mcp-config lacks the shelf")
	}
}

func TestFreshPromptBootstrapsOnceAndChannelFollowsProvider(t *testing.T) {
	f := newFixture(t)
	f.p.Config.Leader = "user"
	if facts := roleFacts(f.p, f.p.Config.Roles["lead"]); facts != "역할 lead(codex) · 다른 역할 dev(claude) · 리더 user (정하기 어려운 것은 `decision`)" {
		t.Fatalf("facts: %q", facts)
	}
	for _, name := range []string{"lead", "dev"} {
		role := f.p.Config.Roles[name]
		args, _ := ProviderArgs(f.p, role, "")
		prompt := args[len(args)-1]
		want := "Orai 역할 세션 · " + name + " · " + f.p.Name() + "\n프로젝트 폴더 " + f.p.Root + " · 역할 지침 " + role.Guide +
			"\n" + roleFacts(f.p, role) + "\n받은편지함: 아직 없음\n`$orai` 스킬의 \"세션 시작\"을 따른다.\n"
		if prompt != want {
			t.Fatalf("%s prompt:\n%s\nwant:\n%s", name, prompt, want)
		}
	}
	bare := f.p.Config.Roles["lead"]
	bare.Guide = ""
	if prompt := Kickoff(f.p, bare, false); strings.Contains(prompt, "역할 지침") {
		t.Fatalf("prompt without a guide:\n%s", prompt)
	}
}

// 시나리오: 새 세션의 프롬프트 / 다시 연 세션의 프롬프트 — no commands or options of
// their own: the skill's "세션 시작" holds them.
func TestKickoffIsShortCommandsAndFacts(t *testing.T) {
	f := newFixture(t)
	for _, name := range []string{"lead", "dev"} {
		role := f.p.Config.Roles[name]
		for _, prompt := range []string{Kickoff(f.p, role, false), Kickoff(f.p, role, true), ClearContext(f.p, role)} {
			for _, gone := range []string{"턴을 끝내기 전", "수락 회신만", "기억나지 않을 때", "하던 작업을 이어간다", "orai inbox", "--", "channel_ready"} {
				if strings.Contains(prompt, gone) {
					t.Fatalf("%s prompt still says %q:\n%s", name, gone, prompt)
				}
			}
		}
		resumed := Kickoff(f.p, role, true)
		if strings.Contains(resumed, f.p.Root) || strings.Count(resumed, "\n") != 3 {
			t.Fatalf("%s resumed prompt:\n%s", name, resumed)
		}
	}
}

// A role in its own worktree gets the same project-relative guide path (no "../..").
func TestWorktreeRoleGetsProjectRelativePaths(t *testing.T) {
	f := newFixture(t)
	away := f.p.Config.Roles["dev"]
	away.Worktree = ".worktrees/dev"
	_ = os.MkdirAll(filepath.Join(f.p.Root, away.Worktree), 0o755)
	prompt := Kickoff(f.p, away, false)
	if !strings.Contains(prompt, "프로젝트 폴더 "+f.p.Root+" · 역할 지침 "+away.Guide+"\n") ||
		strings.Contains(prompt, "../") || strings.Contains(RecoveryContext(f.p, away), "../") {
		t.Fatalf("worktree prompt:\n%s", prompt)
	}
}

func TestCaptureValidIdentity(t *testing.T) {
	f := newFixture(t)
	f.state(t, map[string]any{"session_id": nil})
	if _, err := f.capture(t, f.event(nil), "run-one", "lead"); err != nil {
		t.Fatal(err)
	}
	saved, _ := state.ReadJSON(f.files.State())
	if saved["session_id"] != sid || saved["status"] != "running" || saved["captured_at"] == nil {
		t.Fatalf("state %v", saved)
	}
}

func TestHookRestoresIdentityWithoutRepeatingBootstrap(t *testing.T) {
	f := newFixture(t)
	for _, source := range []string{"startup", "resume", "compact", ""} {
		f.state(t, nil)
		out, err := f.capture(t, f.event(map[string]string{"source": source}), "run-one", "lead")
		if err != nil {
			t.Fatal(err)
		}
		if source != "compact" {
			if out != "" {
				t.Fatalf("%s: the prompt carries it, yet the hook added %q", source, out)
			}
			continue
		}
		var hook struct {
			HookSpecificOutput struct{ AdditionalContext string } `json:"hookSpecificOutput"`
		}
		_ = json.Unmarshal([]byte(out), &hook)
		text := hook.HookSpecificOutput.AdditionalContext
		if !strings.Contains(text, " · lead · ") || !strings.Contains(text, "docs/lead.md") ||
			strings.Count(text, f.p.Root) != 1 || strings.Contains(text, "지침을 읽는다") || len([]rune(text)) >= 300 {
			t.Fatalf("%s context %q", source, text)
		}
	}
}

func TestCaptureRejectsStaleNonceCwdIdentityOrStoppedRun(t *testing.T) {
	f := newFixture(t)
	cases := []struct {
		changes map[string]any
		event   map[string]string
		nonce   string
	}{
		{nil, nil, "old-run"},
		{map[string]any{"session_id": nil}, map[string]string{"cwd": filepath.Join(filepath.Dir(f.p.Root), "other")}, "run-one"},
		{nil, map[string]string{"session_id": otherSID}, "run-one"},
		{map[string]any{"status": "stopped"}, nil, "run-one"},
		{nil, map[string]string{"session_id": "not-a-uuid"}, "run-one"},
	}
	for i, tc := range cases {
		original := f.state(t, tc.changes)
		if _, err := f.capture(t, f.event(tc.event), tc.nonce, "lead"); err == nil {
			t.Fatalf("case %d accepted", i)
		}
		if after, _ := state.ReadJSON(f.files.State()); !equalJSON(after, original) {
			t.Fatalf("case %d changed state", i)
		}
	}
	if _, err := f.capture(t, f.event(nil), "run-one", "ghost"); err == nil || !strings.Contains(err.Error(), "not configured") {
		t.Fatalf("unconfigured role: %v", err)
	}
}

// Scenario: 폴더를 옮긴 뒤 compact한다
func TestCaptureKeepsContextAfterTheSessionMovedFolders(t *testing.T) {
	f := newFixture(t)
	for _, source := range []string{"compact", "resume"} {
		for _, cwd := range []string{filepath.Join(f.p.Root, "internal"), t.TempDir()} {
			f.state(t, map[string]any{"status": "running", "transcript": "before.jsonl"})
			out, err := f.capture(t, f.event(map[string]string{"source": source, "cwd": cwd}), "run-one", "lead")
			if err != nil {
				t.Fatalf("%s from %s: %v", source, cwd, err)
			}
			if (source == "compact") != strings.Contains(out, " · lead · ") {
				t.Fatalf("%s from %s: context %q", source, cwd, out)
			}
			saved, _ := state.ReadJSON(f.files.State())
			if saved["session_id"] != sid || saved["cwd"] != f.p.Root || saved["status"] != "running" {
				t.Fatalf("%s from %s: state %v", source, cwd, saved)
			}
		}
	}
}

// Scenario: 서브에이전트에서 온 hook
func TestCaptureIgnoresSubagentHooks(t *testing.T) {
	f := newFixture(t)
	for i, event := range []map[string]string{
		{"source": "compact", "cwd": t.TempDir()},
		{"source": "startup", "session_id": otherSID},
		{"source": "clear", "session_id": otherSID, "cwd": t.TempDir()},
		{"source": "startup", "transcript_path": "subagent.jsonl"},
	} {
		event["agent_id"] = "a76a8e781cdbaaba4"
		before := f.state(t, map[string]any{"status": "running", "transcript": "before.jsonl"})
		out, err := f.capture(t, f.event(event), "run-one", "lead")
		if err != nil || out != "" {
			t.Fatalf("case %d: out %q err %v", i, out, err)
		}
		if after, _ := state.ReadJSON(f.files.State()); !equalJSON(after, before) {
			t.Fatalf("case %d: state changed to %v", i, after)
		}
	}
}

// A same-ID hook keeps the recorded transcript; Codex gives subagent hooks the parent's ID.
func TestCaptureKeepsTheRecordedTranscriptForTheSameID(t *testing.T) {
	f := newFixture(t)
	f.state(t, map[string]any{"status": "running", "transcript": "before.jsonl"})
	if _, err := f.capture(t, f.event(map[string]string{"transcript_path": "other.jsonl"}), "run-one", "lead"); err != nil {
		t.Fatal(err)
	}
	if saved, _ := state.ReadJSON(f.files.State()); saved["transcript"] != "before.jsonl" {
		t.Fatalf("state %v", saved)
	}
}

func equalJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func TestCaptureIgnoresOtherEventsAndNonOraiSessions(t *testing.T) {
	f := newFixture(t)
	original := f.state(t, nil)
	if _, err := f.capture(t, f.event(map[string]string{"hook_event_name": "Stop"}), "run-one", "lead"); err != nil {
		t.Fatal(err)
	}
	clearOraiEnv(t)
	if err := Capture(f.p, strings.NewReader("not json"), &bytes.Buffer{}); err != nil {
		t.Fatal("outside a role session the hook is a no-op:", err)
	}
	if after, _ := state.ReadJSON(f.files.State()); !equalJSON(after, original) {
		t.Fatal("state changed")
	}
}

func TestSavedSessionRequiresExactRecordedTranscript(t *testing.T) {
	f := newFixture(t)
	transcript := filepath.Join(f.p.Root, "recorded.jsonl")
	_ = os.WriteFile(transcript, []byte("{}\n"), 0o600)
	saved := f.state(t, map[string]any{"transcript": transcript})
	role := f.p.Config.Roles["lead"]
	if err := ValidateSaved(saved, role, f.p.Root); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(transcript)
	_ = os.WriteFile(filepath.Join(f.p.Root, "newer.jsonl"), []byte("{}\n"), 0o600)
	if err := ValidateSaved(saved, role, f.p.Root); err == nil || !strings.Contains(err.Error(), "transcript is unavailable") {
		t.Fatalf("latest transcript must not be guessed: %v", err)
	}
	for _, changes := range []map[string]any{{"provider": "claude"}, {"cwd": "/wrong"}, {"session_id": nil}} {
		if err := ValidateSaved(f.state(t, changes), role, f.p.Root); err == nil {
			t.Fatalf("accepted %v", changes)
		}
	}
}

func TestLockBlocksSecondLaunchAndIsPerProject(t *testing.T) {
	f := newFixture(t)
	if state.Locked(f.files) {
		t.Fatal("locked before start")
	}
	first, err := state.RoleLock(f.files)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Locked(f.files) {
		t.Fatal("not locked")
	}
	if _, err := state.RoleLock(f.files); err == nil || !strings.Contains(err.Error(), "already running") {
		t.Fatalf("second lock: %v", err)
	}
	other := writeProject(t, filepath.Join(t.TempDir(), "other"), twoRoles)
	if lock, err := state.RoleLock(other.RoleFiles("lead")); err != nil {
		t.Fatal("another project's role must not be blocked:", err)
	} else {
		lock.Close()
	}
	first.Close()
	if state.Locked(f.files) {
		t.Fatal("lock not released")
	}
}

func TestDryRunChangesNothingAndLaunchesNothing(t *testing.T) {
	f := newFixture(t)
	// Only git on PATH: a dry run must not need the provider binaries.
	bin := t.TempDir()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not installed")
	}
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	before := listTree(f.p.Root)
	var out bytes.Buffer
	code, err := Launch(f.p, "lead", false, true, false, &out, &bytes.Buffer{})
	if err != nil || code != 0 {
		t.Fatal(code, err)
	}
	if after := listTree(f.p.Root); strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Fatalf("dry run wrote files: %v", after)
	}
	var plan map[string]any
	_ = json.Unmarshal(out.Bytes(), &plan)
	if plan["project"] != f.p.Root || plan["mail_root"] != f.p.MailRoot() || plan["resume"] != false {
		t.Fatalf("plan %v", plan)
	}
	if command, _ := plan["command"].([]any); len(command) == 0 || command[0] != "codex" {
		t.Fatalf("command %v", plan["command"])
	}
}

func listTree(root string) []string {
	var paths []string
	_ = filepath.Walk(root, func(path string, _ os.FileInfo, _ error) error {
		paths = append(paths, path)
		return nil
	})
	return paths
}

func TestUnknownRoleAndNestedLaunchAreRefused(t *testing.T) {
	f := newFixture(t)
	if code, err := Launch(f.p, "senior", false, true, false, &bytes.Buffer{}, &bytes.Buffer{}); code != 2 || err == nil ||
		!strings.Contains(err.Error(), `unknown role "senior"`) {
		t.Fatal(code, err)
	}
	t.Setenv("ORAI_ROLE", "dev")
	t.Setenv("ORAI_PROJECT", f.p.Root)
	t.Setenv("ORAI_SESSION", "orai")
	if _, err := Launch(f.p, "lead", false, true, false, &bytes.Buffer{}, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "already inside") {
		t.Fatal(err)
	}
}

func TestDeclaredBranchIsEnforced(t *testing.T) {
	clearOraiEnv(t)
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", "-b", "trunk", dir).Run(); err != nil {
		t.Fatal(err)
	}
	p := writeProject(t, dir, strings.Replace(twoRoles, `provider = "codex"`, "provider = \"codex\"\nbranch = \"release\"", 1))
	role := p.Config.Roles["lead"]
	if err := CheckWorktree(role, p.Root); err == nil || !strings.Contains(err.Error(), "must be on branch release") {
		t.Fatal(err)
	}
	plain := writeProject(t, t.TempDir(), twoRoles)
	if err := CheckWorktree(role, plain.Root); err == nil || !strings.Contains(err.Error(), "not a Git worktree") {
		t.Fatal(err)
	}
	sub := writeProject(t, filepath.Join(dir, "app"), twoRoles)
	if err := CheckWorktree(sub.Config.Roles["dev"], sub.Root); err != nil {
		t.Fatal("a project in a repo subdirectory may use its root as worktree:", err)
	}
}

func TestChildEnvDropsForeignContextAndBindsIdentity(t *testing.T) {
	f := newFixture(t)
	t.Setenv("AM_ME", "wrong")
	t.Setenv("AM_ROOT", "/wrong")
	t.Setenv("AMQ_GLOBAL_ROOT", "/other")
	t.Setenv("ORAI_PROJECT", "/other")
	env := map[string]string{}
	for _, kv := range childEnv(f.p, f.p.Config.Roles["lead"], "n1") {
		key, value, _ := strings.Cut(kv, "=")
		if _, dup := env[key]; dup {
			t.Fatalf("duplicate %s", key)
		}
		env[key] = value
	}
	if env["AM_ME"] != "lead" || env["AM_ROOT"] != f.p.MailRoot() || env["ORAI_PROJECT"] != f.p.Root ||
		env["ORAI_MAIL_ROOT"] != f.p.MailRoot() || env["ORAI_RUN_NONCE"] != "n1" {
		t.Fatalf("env %v", env)
	}
	if _, leaked := env["AMQ_GLOBAL_ROOT"]; leaked {
		t.Fatal("AMQ_GLOBAL_ROOT leaked")
	}
}

// OpenSpec's telemetry is off in a role session of a project that declares OpenSpec,
// whatever the calling shell set, and untouched when the project turns it on or does
// not use OpenSpec.
func TestChildEnvKeepsOpenSpecTelemetryOffUnlessTheProjectTurnsItOn(t *testing.T) {
	clearOraiEnv(t)
	t.Setenv("OPENSPEC_TELEMETRY", "1")
	for _, tc := range []struct{ extra, want string }{
		{"", "1"},
		{"\n[integrations.openspec]\n", "0"},
		{"\n[integrations.openspec]\ntelemetry = true\n", "1"},
	} {
		p := writeProject(t, t.TempDir(), twoRoles+tc.extra)
		var values []string
		for _, kv := range childEnv(p, p.Config.Roles["lead"], "n1") {
			if value, ok := strings.CutPrefix(kv, "OPENSPEC_TELEMETRY="); ok {
				values = append(values, value)
			}
		}
		if len(values) != 1 || values[0] != tc.want {
			t.Errorf("with %q: OPENSPEC_TELEMETRY = %v, want [%s]", tc.extra, values, tc.want)
		}
	}
}

// CodeGraph's usage reporting follows the same rule as OpenSpec's.
func TestChildEnvKeepsCodegraphTelemetryOffUnlessTheProjectTurnsItOn(t *testing.T) {
	clearOraiEnv(t)
	t.Setenv("CODEGRAPH_TELEMETRY", "1")
	for _, tc := range []struct{ extra, want string }{
		{"", "1"},
		{"\n[integrations.codegraph]\n", "0"},
		{"\n[integrations.codegraph]\ntelemetry = true\n", "1"},
	} {
		p := writeProject(t, t.TempDir(), twoRoles+tc.extra)
		var values []string
		for _, kv := range childEnv(p, p.Config.Roles["lead"], "n1") {
			if value, ok := strings.CutPrefix(kv, "CODEGRAPH_TELEMETRY="); ok {
				values = append(values, value)
			}
		}
		if len(values) != 1 || values[0] != tc.want {
			t.Errorf("with %q: CODEGRAPH_TELEMETRY = %v, want [%s]", tc.extra, values, tc.want)
		}
	}
}

func TestStatusCountsPendingWithoutConsuming(t *testing.T) {
	f := newFixture(t)
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Send("user", []string{"lead"}, "hi", mail.SendOptions{}); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for i := 0; i < 2; i++ {
		out.Reset()
		if err := Status(f.p, &out); err != nil {
			t.Fatal(err)
		}
	}
	var rows []RoleStatus
	_ = json.Unmarshal(out.Bytes(), &rows)
	if len(rows) != 2 || rows[1].Role != "lead" || rows[1].Pending == nil || *rows[1].Pending != 1 || rows[1].Running {
		t.Fatalf("status %s", out.String())
	}
}

func TestDiagnoseReportsRolesMailAndMissingWorktree(t *testing.T) {
	clearOraiEnv(t)
	dir := t.TempDir()
	_ = exec.Command("git", "init", "-q", "-b", "trunk", dir).Run()
	p := writeProject(t, dir, strings.Replace(twoRoles, "worktree = \".\"\nguide = \"docs/dev.md\"", "worktree = \".worktrees/dev\"\nguide = \"docs/dev.md\"", 1))
	diagnose := func() map[string]string {
		byName := map[string]string{}
		for _, c := range Diagnose(p) {
			byName[c.Component] = c.Status + "|" + c.Reason + "|" + c.NextAction
		}
		return byName
	}
	// A declared guide that does not exist is reported: the role would be told to read it.
	byName := diagnose()
	if !strings.HasPrefix(byName["role.lead"], "degraded|role guide is missing: docs/lead.md|`orai setup`") {
		t.Fatalf("missing guide: %v", byName)
	}
	_ = os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "docs/lead.md"), []byte("# lead\n"), 0o644)
	byName = diagnose()
	// A role whose worktree was never made here and that has no saved conversation is
	// not set up on this computer: that is a choice, so it is offered as a step and not
	// counted as a fault. The step asks for the first commit, as this repository has none.
	if !strings.HasPrefix(byName["mail"], "not-ready") || !strings.HasPrefix(byName["role.lead"], "healthy") ||
		!strings.HasPrefix(byName["role.dev"], "not-configured|not set up on this computer (no .worktrees/dev folder, no saved conversation)|To run this role here: Make the first commit") ||
		!strings.Contains(byName["role.dev"], "`orai setup` (adds the worktree .worktrees/dev on branch orai/dev)") {
		t.Fatalf("checks %v", byName)
	}
	// Once it has run here, a missing worktree is a fault again.
	if err := state.WriteJSON(p.RoleFiles("dev").State(), map[string]any{"provider": "claude"}); err != nil {
		t.Fatal(err)
	}
	if byName = diagnose(); !strings.HasPrefix(byName["role.dev"], "degraded|missing role worktree: .worktrees/dev|") {
		t.Fatalf("a role that ran here: %v", byName)
	}
	noRoles := writeProject(t, t.TempDir(), "schema = 2\n")
	if got := Diagnose(noRoles); got[1].Status != "not-configured" {
		t.Fatalf("mail without roles: %+v", got[1])
	}
}

// orai.local.toml decides what runs here, and status says so. Changing a role's model
// locally keeps its saved conversation; changing its provider does not, exactly as when
// orai.toml itself is edited.
func TestLocalSettingsAreWhatRunsAndStatusNamesThem(t *testing.T) {
	clearOraiEnv(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "orai.local.toml"),
		[]byte("[roles.lead]\nmodel = \"mine\"\n\n[roles.scratch]\nprovider = \"claude\"\nworktree = \".\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := writeProject(t, dir, twoRoles)
	lead := p.Config.Roles["lead"]
	if args, _ := ProviderArgs(p, lead, ""); !containsArg(args, "mine") || containsArg(args, "gpt-test") {
		t.Fatalf("launch does not use the local model: %v", args)
	}
	var out bytes.Buffer
	if err := Status(p, &out); err != nil {
		t.Fatal(err)
	}
	var rows []RoleStatus
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil || len(rows) != 3 {
		t.Fatalf("status: %v %s", err, out.String())
	}
	byRole := map[string]RoleStatus{}
	for _, row := range rows {
		byRole[row.Role] = row
	}
	if got := byRole["lead"]; got.Model != "mine" || got.Effort != "medium" || got.Worktree != "." || strings.Join(got.Local, ",") != "model" {
		t.Fatalf("lead: %+v", got)
	}
	if got := byRole["scratch"]; strings.Join(got.Local, ",") != "." || got.Provider != "claude" {
		t.Fatalf("scratch: %+v", got)
	}
	if got := byRole["dev"]; len(got.Local) != 0 || got.Model != "opus" {
		t.Fatalf("dev: %+v", got)
	}
	for _, c := range Diagnose(p) {
		if c.Component == "project" && (c.Status != "healthy" || !strings.Contains(c.Reason, "orai.local.toml is applied over it and sets roles.lead.model, roles.scratch")) {
			t.Fatalf("project check: %+v", c)
		}
	}

	transcript := filepath.Join(dir, "transcript.jsonl")
	_ = os.WriteFile(transcript, []byte("{}\n"), 0o600)
	saved := map[string]any{"provider": "codex", "cwd": p.Root, "session_id": "0199a213-81c0-7800-8aa1-bbab2a035a53", "transcript": transcript}
	if err := ValidateSaved(saved, lead, p.Root); err != nil {
		t.Fatalf("a local model change lost the saved conversation: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "orai.local.toml"), []byte("[roles.lead]\nprovider = \"claude\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	moved, err := project.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateSaved(saved, moved.Config.Roles["lead"], p.Root); err == nil || !strings.Contains(err.Error(), "--fresh") {
		t.Fatalf("a local provider change resumed the old conversation: %v", err)
	}
}

func containsArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}

// 시나리오: 받지 않은 메시지가 있는 재개
func TestRecoveryContextCountsUnreadMailWithoutReceiving(t *testing.T) {
	f := newFixture(t)
	role := f.p.Config.Roles["lead"]
	if text := RecoveryContext(f.p, role); strings.Contains(text, "받지 않은") {
		t.Fatalf("no mailbox yet, no note: %s", text)
	}
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"one", "two"} {
		if _, err := root.Send("dev", []string{"lead"}, body, mail.SendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "받은편지함: 새 메시지 2") {
		t.Fatalf("recovery context: %s", text)
	}
	if pending, _ := root.Pending("lead"); len(pending) != 2 {
		t.Fatalf("the note received mail: %v", pending)
	}
}

// 시나리오: 답하지 않은 요청이 있는 재개 / 메일함을 읽지 못한다
func TestSessionContextsAnnounceOwedRequests(t *testing.T) {
	f := newFixture(t)
	role := f.p.Config.Roles["lead"]
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "받은편지함: 비어 있음") {
		t.Fatalf("nothing owed: %s", text)
	}
	root.Send("dev", []string{"lead"}, "왜?", mail.SendOptions{Kind: "question"})
	todo, _ := root.Send("dev", []string{"lead"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	root.Send("dev", []string{"lead"}, "참고", mail.SendOptions{Kind: "status"})
	root.Drain("lead", 0, false) // read, not answered
	for name, text := range map[string]string{"recovery": RecoveryContext(f.p, role), "clear": ClearContext(f.p, role),
		"resumed": Kickoff(f.p, role, true)} {
		if !strings.Contains(text, "받은편지함: 답할 요청 2\n") {
			t.Fatalf("%s context: %s", name, text)
		}
	}
	if pending, _ := root.Pending("lead"); len(pending) != 0 {
		t.Fatalf("pending after drain: %v", pending)
	}

	// 시나리오: 시한이 지난 요청
	if err := work.ArmFollowUp(root, "dev", todo, "todo", 10*time.Minute); err != nil {
		t.Fatal(err)
	}
	saved := Now
	t.Cleanup(func() { Now = saved })
	Now = func() time.Time { return time.Now().Add(25 * time.Minute) }
	if text := Kickoff(f.p, role, true); !strings.Contains(text, "답할 요청 2 (시한 지남 1)") {
		t.Fatalf("overdue: %s", text)
	}
	// The requester's notice replaces the timer; the deadline stays past.
	if n, err := work.PromoteFollowUps(root, "dev", Now()); n != 1 || err != nil {
		t.Fatalf("promote: %d %v", n, err)
	}
	if text := Kickoff(f.p, role, true); !strings.Contains(text, "답할 요청 2 (시한 지남 1)") {
		t.Fatalf("overdue after the notice: %s", text)
	}
	Now = saved

	// 시나리오: 읽고 답하지 않은 결정 요청 (add-work-board)
	root.Send("dev", []string{"lead"}, "질문: 어느 DB?", mail.SendOptions{Kind: "decision", Thread: "decision/db"})
	root.Drain("lead", 0, false)
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "답할 요청 3") {
		t.Fatalf("a decision asked for: %s", text)
	}

	// 시나리오: 메일함을 읽지 못한다
	marks := filepath.Join(f.p.StateDir(), "open-requests", "lead.json")
	os.MkdirAll(filepath.Dir(marks), 0o755)
	os.WriteFile(marks, []byte("{broken"), 0o644)
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "답할 요청 확인 못 함") {
		t.Fatalf("unreadable: %s", text)
	}
}

// 시나리오: 새 세션 / 같은 세션의 재개 / 다른 역할 (인계)
func TestNewSessionsAreToldAboutHandoffs(t *testing.T) {
	f := newFixture(t)
	lead, dev := f.p.Config.Roles["lead"], f.p.Config.Roles["dev"]
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	base := Kickoff(f.p, lead, false)
	if strings.Contains(base, "인계") {
		t.Fatalf("no handoff, no note: %s", base)
	}
	note, err := work.WriteHandoff(root, "lead", "save", "목표: 저장 확인\n\n본문은 문맥에 넣지 않는다")
	if err != nil {
		t.Fatal(err)
	}
	_ = note
	fresh := Kickoff(f.p, lead, false)
	if !strings.Contains(fresh, "받은편지함: 인계 1\n") || strings.Contains(fresh, "본문은 문맥에") || strings.Contains(fresh, "목표") {
		t.Fatalf("new session prompt: %s", fresh)
	}
	if clear := ClearContext(f.p, lead); !strings.Contains(clear, "인계 1") {
		t.Fatalf("clear context: %s", clear)
	}
	for name, text := range map[string]string{"resumed": Kickoff(f.p, lead, true), "recovery": RecoveryContext(f.p, lead),
		"other role": Kickoff(f.p, dev, false)} {
		if strings.Contains(text, "인계") {
			t.Fatalf("%s must not mention the handoff: %s", name, text)
		}
	}
	if _, err := work.CloseHandoff(root, "lead", "save", ""); err != nil {
		t.Fatal(err)
	}
	if text := Kickoff(f.p, lead, false); text != base {
		t.Fatalf("an ended handoff is still offered:\n%s", text)
	}
}

// 시나리오: 역할 세션이 역할 mise 환경을 받는다
func TestRoleSessionGetsTheRoleEnvironment(t *testing.T) {
	f := newFixture(t)
	oldRun, oldAvail := roleenv.Run, roleenv.Available
	defer func() { roleenv.Run, roleenv.Available = oldRun, oldAvail }()
	roleenv.Available = func() bool { return true }
	var miseEnv string
	roleenv.Run = func(dir string, env []string, args ...string) ([]byte, error) {
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, "MISE_ENV="); ok {
				miseEnv = v
			}
		}
		return []byte(`{"API_URL":"https://dev","ORAI_ROLE":"spoofed"}`), nil
	}
	t.Setenv("MISE_ENV", "ci,dev")
	env, warning := roleEnv(f.p, f.p.Config.Roles["lead"], f.p.Root, childEnv(f.p, f.p.Config.Roles["lead"], "n1"))
	got := strings.Join(env, "\n")
	if warning != "" || miseEnv != "ci,lead" || !strings.Contains(got, "API_URL=https://dev") ||
		!strings.Contains(got, "ORAI_ROLE=lead") || strings.Contains(got, "spoofed") || !strings.Contains(got, "MISE_ENV=ci,lead") {
		t.Fatalf("warning %q MISE_ENV %q env:\n%s", warning, miseEnv, got)
	}

	roleenv.Run = func(string, []string, ...string) ([]byte, error) { return nil, errors.New("config not trusted") }
	if _, warning := roleEnv(f.p, f.p.Config.Roles["lead"], f.p.Root, nil); !strings.Contains(warning, "orai doctor") {
		t.Fatalf("untrusted: %q", warning)
	}

	file := filepath.Join(t.TempDir(), "claude.env")
	writeClaudeEnv(file)
	writeClaudeEnv(file)
	if data, _ := os.ReadFile(file); strings.Count(string(data), claudeEnvLine) != 1 {
		t.Fatalf("env file:\n%s", data)
	}
}
