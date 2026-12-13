package runtime

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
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
		if index(args, "--last") >= 0 || !strings.Contains(args[len(args)-1], "역할 세션을 다시 열었다") {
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
	for _, name := range []string{"lead", "dev"} {
		role := f.p.Config.Roles[name]
		args, _ := ProviderArgs(f.p, role, "")
		prompt := args[len(args)-1]
		if strings.Count(strings.Join(args, "\n"), "위 문서를 읽는다") != 1 || !strings.Contains(prompt, "orai inbox") {
			t.Fatalf("%s prompt %q", name, prompt)
		}
		// The basics, each on its own line: identity, the project root, then the three
		// documents with paths relative to that root.
		for _, line := range []string{
			"- 역할: " + name,
			"- 프로젝트 폴더: " + f.p.Root,
			"- 프로젝트 지침: AGENTS.md",
			"- 역할 지침: " + role.Guide,
			"- Orai 사용법: .agents/skills/orai/SKILL.md",
		} {
			if !strings.Contains(prompt, line+"\n") {
				t.Fatalf("%s prompt lacks %q:\n%s", name, line, prompt)
			}
		}
		if strings.Contains(prompt, "channel_ready") != (role.Provider == "claude") {
			t.Fatalf("%s channel_ready mismatch", name)
		}
		// The project folder is the one absolute path; documents are relative.
		if strings.Count(prompt, f.p.Root) != 1 {
			t.Fatalf("%s prompt should name the project root exactly once:\n%s", name, prompt)
		}
		// A reopened session already knows who it is: a few lines, no reading list, and
		// the documents only as a pointer for when something changed.
		resumed := Kickoff(f.p, role, true)
		if !strings.HasPrefix(resumed, "Orai `"+name+"` 역할 세션을 다시 열었다.\n") ||
			strings.Contains(resumed, "## ") || strings.Contains(resumed, "문서를 읽는다") ||
			!strings.Contains(resumed, "orai inbox") || !strings.Contains(resumed, "AGENTS.md, "+role.Guide) ||
			strings.Count(resumed, f.p.Root) != 1 || strings.Count(resumed, "\n") > 7 || len(resumed) >= len(prompt) {
			t.Fatalf("%s resumed prompt:\n%s", name, resumed)
		}
		if strings.Contains(resumed, "channel_ready") != (role.Provider == "claude") {
			t.Fatalf("%s resumed channel_ready mismatch", name)
		}
	}
	// Shared steps are always in the prompt. What only some roles need is in the role's
	// guide: when the guide has a start section the prompt points at it, and a Claude
	// role is told about channel_ready directly unless that section covers it.
	dev, lead := f.p.Config.Roles["dev"], f.p.Config.Roles["lead"]
	follow := `역할 지침의 "세션 시작" 절을 따른다.`
	write := func(role config.Role, text string) {
		path := filepath.Join(f.p.Root, role.Guide)
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, []byte(text), 0o644)
	}
	write(dev, "# dev\n\n"+scaffold.StartHeading+"\n\n1. orai MCP의 `channel_ready` 도구를 호출한다.\n")
	write(lead, "# lead\n\n## 책임\n")
	for _, resumed := range []bool{false, true} {
		prompt := Kickoff(f.p, dev, resumed)
		if !strings.Contains(prompt, follow) || strings.Contains(prompt, "channel_ready") ||
			!strings.Contains(prompt, "orai inbox") || strings.Index(prompt, follow) > strings.Index(prompt, "orai inbox") {
			t.Fatalf("resumed=%v Claude prompt with a guide section:\n%s", resumed, prompt)
		}
		// A Codex role has nothing of its own: no pointer, only the shared steps.
		prompt = Kickoff(f.p, lead, resumed)
		if strings.Contains(prompt, follow) || strings.Contains(prompt, "channel_ready") || !strings.Contains(prompt, "orai inbox") {
			t.Fatalf("resumed=%v Codex prompt:\n%s", resumed, prompt)
		}
	}
	write(dev, "# dev\n\n"+scaffold.StartHeading+"\n\n1. 오늘 날짜의 작업 기록을 연다.\n")
	if prompt := Kickoff(f.p, dev, true); !strings.Contains(prompt, "channel_ready") || !strings.Contains(prompt, follow) {
		t.Fatalf("a Claude guide section without channel_ready must not be relied on for it:\n%s", prompt)
	}
	_ = os.Remove(filepath.Join(f.p.Root, dev.Guide))
	_ = os.Remove(filepath.Join(f.p.Root, lead.Guide))

	// A role in its own worktree gets the same project-relative paths (no "../.."), and
	// the project root tells it where they resolve.
	away := dev
	away.Worktree = ".worktrees/dev"
	_ = os.MkdirAll(filepath.Join(f.p.Root, away.Worktree), 0o755)
	prompt := Kickoff(f.p, away, false)
	for _, line := range []string{
		"- 프로젝트 폴더: " + f.p.Root,
		"## 문서 (경로는 프로젝트 폴더 기준)",
		"- 프로젝트 지침: AGENTS.md",
		"- 역할 지침: " + away.Guide,
		"- Orai 사용법: .agents/skills/orai/SKILL.md",
	} {
		if !strings.Contains(prompt, line+"\n") {
			t.Fatalf("worktree prompt lacks %q:\n%s", line, prompt)
		}
	}
	if strings.Contains(prompt, "../") || strings.Contains(RecoveryContext(f.p, away), "../") {
		t.Fatalf("worktree prompt climbs out of the working folder:\n%s", prompt)
	}

	// A role without a guide says so instead of pointing at a file that is not there.
	bare := f.p.Config.Roles["lead"]
	bare.Guide = ""
	if prompt := Kickoff(f.p, bare, false); !strings.Contains(prompt, "- 역할 지침: 없음") {
		t.Fatalf("prompt without a guide:\n%s", prompt)
	}
}

// 시나리오: 새 세션의 프롬프트 / 다시 연 세션의 프롬프트
func TestKickoffTellsWhenATurnMayEnd(t *testing.T) {
	f := newFixture(t)
	check := "턴을 끝내기 전에 `orai inbox --open`으로 받은 요청마다 다음 메시지"
	for _, name := range []string{"lead", "dev"} {
		role := f.p.Config.Roles[name]
		fresh := Kickoff(f.p, role, false)
		accept := "수락 회신만 보내고 턴을 끝내지 않는다"
		if !strings.Contains(fresh, accept) || !strings.Contains(fresh, check) ||
			strings.Index(fresh, "`orai inbox`로 받은") > strings.Index(fresh, accept) ||
			strings.Index(fresh, accept) > strings.Index(fresh, check) {
			t.Fatalf("%s fresh prompt lacks the turn-end steps in order:\n%s", name, fresh)
		}
		if resumed := Kickoff(f.p, role, true); !strings.Contains(resumed, check) {
			t.Fatalf("%s resumed prompt lacks the turn-end check:\n%s", name, resumed)
		}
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
		var hook struct {
			HookSpecificOutput struct{ AdditionalContext string } `json:"hookSpecificOutput"`
		}
		_ = json.Unmarshal([]byte(out), &hook)
		text := hook.HookSpecificOutput.AdditionalContext
		if !strings.Contains(text, "역할=lead") || !strings.Contains(text, "역할 지침=docs/lead.md") ||
			strings.Count(text, f.p.Root) != 1 || strings.Contains(text, "읽어라") ||
			len([]rune(text)) >= 300 {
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
			if !strings.Contains(out, "역할=lead") {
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
		!strings.Contains(byName["role.dev"], "git worktree add .worktrees/dev") {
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
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "받지 않은 메시지 2건") || !strings.Contains(text, "orai inbox") {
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
	if text := RecoveryContext(f.p, role); strings.Contains(text, "답할 요청") {
		t.Fatalf("no mailbox yet, no note: %s", text)
	}
	root := mail.Root(f.p.MailRoot())
	if err := mail.Init(root, f.p.Config.Handles()); err != nil {
		t.Fatal(err)
	}
	if text := RecoveryContext(f.p, role); strings.Contains(text, "답할 요청") {
		t.Fatalf("nothing owed, no note: %s", text)
	}
	question, _ := root.Send("dev", []string{"lead"}, "왜?", mail.SendOptions{Kind: "question"})
	todo, _ := root.Send("dev", []string{"lead"}, "todo: ops\n\n조건", mail.SendOptions{Kind: "todo", Thread: "todo/ops"})
	root.Send("dev", []string{"lead"}, "참고", mail.SendOptions{Kind: "status"})
	root.Drain("lead", 0, false) // read, not answered
	for name, text := range map[string]string{"recovery": RecoveryContext(f.p, role), "clear": ClearContext(f.p, role)} {
		if !strings.Contains(text, "답할 요청 2건") || !strings.Contains(text, mail.ShortID(question.ID)+" question←dev") ||
			!strings.Contains(text, mail.ShortID(todo.ID)+" todo←dev") || !strings.Contains(text, "→ orai inbox --open") {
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
	if text := RecoveryContext(f.p, role); !strings.Contains(text, mail.ShortID(todo.ID)+" todo←dev 25분 (시한 15분 지남)") {
		t.Fatalf("overdue: %s", text)
	}
	Now = saved
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "(시한 9분 남음)") && !strings.Contains(text, "(시한 10분 남음)") {
		t.Fatalf("due later: %s", text)
	}

	// 시나리오: 여섯 건 이상
	var ids []string
	for i := 0; i < 5; i++ {
		sent, _ := root.Send("dev", []string{"lead"}, fmt.Sprint("질문 ", i), mail.SendOptions{Kind: "question"})
		ids = append(ids, sent.ID)
	}
	text := RecoveryContext(f.p, role)
	if !strings.Contains(text, "답할 요청 7건") || !strings.Contains(text, "외 2건") ||
		!strings.Contains(text, mail.ShortID(question.ID)) || strings.Contains(text, mail.ShortID(ids[4])) {
		t.Fatalf("seven owed: %s", text)
	}
	marks := filepath.Join(f.p.StateDir(), "open-requests", "lead.json")
	os.MkdirAll(filepath.Dir(marks), 0o755)
	os.WriteFile(marks, []byte("{broken"), 0o644)
	if text := RecoveryContext(f.p, role); !strings.Contains(text, "답할 요청을 확인하지 못함") || !strings.Contains(text, "orai inbox --open") {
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
	fresh := Kickoff(f.p, lead, false)
	if !strings.Contains(fresh, "save "+mail.ShortID(note.ID)) || !strings.Contains(fresh, `"목표: 저장 확인"`) ||
		!strings.Contains(fresh, "orai handoff --show --work save") || strings.Contains(fresh, "본문은 문맥에") {
		t.Fatalf("new session prompt: %s", fresh)
	}
	if clear := ClearContext(f.p, lead); !strings.Contains(clear, "orai handoff --show --work save") {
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
