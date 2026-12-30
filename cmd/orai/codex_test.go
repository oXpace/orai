package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/mail"
)

// The contract between a role session and the real Codex CLI: what Orai passes to it, the
// hooks it runs and the environment it runs them and commands in, `codex queue`. The
// model is a local server that plays the Responses API and the Codex home is empty, so
// it needs no login and touches neither ~/.codex nor a running Codex. `mise run compat`
// runs it (ORAI_REAL_CODEX=1); Codex is the user's own install.

// waitLimit ends a wait for Codex; a passing run waits far less.
const waitLimit = 30 * time.Second

// fakeModel plays the Responses API. A user message with askEnv makes the model run a
// command that prints the session's identity; one with askHang is never answered.
type fakeModel struct {
	*httptest.Server
	mu       sync.Mutex
	requests []modelRequest
}

// modelRequest is one request for the role's conversation: the whole input, the user
// text since the model last said anything, and the last command's output.
type modelRequest struct{ all, user, output string }

const (
	askEnv      = "CHECK-ENV"
	askHang     = "HANG-HERE"
	identityCmd = `echo "role=$ORAI_ROLE; me=$AM_ME; project=$ORAI_PROJECT; nonce=$ORAI_RUN_NONCE;"`
)

func newFakeModel(t *testing.T) *fakeModel {
	m := &fakeModel{}
	m.Server = httptest.NewServer(http.HandlerFunc(m.respond))
	t.Cleanup(m.Close)
	return m
}

func (m *fakeModel) respond(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Input []struct {
			Type, Role string
			Content    json.RawMessage
			Output     json.RawMessage
		}
		Tools []json.RawMessage
	}
	if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/responses") || json.NewDecoder(r.Body).Decode(&body) != nil {
		http.NotFound(w, r)
		return
	}
	var req modelRequest
	for _, item := range body.Input {
		text := string(item.Content)
		req.all += text + "\n"
		switch {
		case item.Type == "message" && item.Role == "user":
			req.user += text + "\n"
		case item.Type == "function_call_output":
			req.user, req.output = "", string(item.Output)
		case item.Role == "assistant" || item.Type == "function_call":
			req.user, req.output = "", ""
		}
	}
	if len(body.Tools) > 0 { // without tools it is Codex asking for a title
		m.mu.Lock()
		m.requests = append(m.requests, req)
		m.mu.Unlock()
	}
	w.Header().Set("Content-Type", "text/event-stream")
	event := func(kind string, value map[string]any) {
		value["type"] = kind
		data, _ := json.Marshal(value)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", kind, data)
		w.(http.Flusher).Flush()
	}
	id := "resp_" + strconv.FormatInt(time.Now().UnixNano(), 36)
	event("response.created", map[string]any{"response": map[string]any{"id": id}})
	item := map[string]any{"type": "message", "role": "assistant", "id": "msg_" + id,
		"content": []any{map[string]any{"type": "output_text", "text": "ok"}}}
	// A cut turn leaves its message without an answer, so the later of the two counts.
	hang, env := strings.LastIndex(req.user, askHang), strings.LastIndex(req.user, askEnv)
	if len(body.Tools) > 0 && hang > env {
		<-r.Context().Done() // Codex drops the connection when the turn is interrupted
		return
	}
	if len(body.Tools) > 0 && env > hang {
		args, _ := json.Marshal(map[string]any{"cmd": identityCmd})
		item = map[string]any{"type": "function_call", "id": "fc_" + id, "call_id": "call_" + id,
			"name": "exec_command", "arguments": string(args)}
	}
	event("response.output_item.done", map[string]any{"output_index": 0, "item": item})
	event("response.completed", map[string]any{"response": map[string]any{"id": id,
		"usage": map[string]any{"input_tokens": 1, "output_tokens": 1, "total_tokens": 2}}})
}

// after returns the first request from number n on that match accepts.
func (m *fakeModel) after(n int, match func(modelRequest) bool) (modelRequest, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, req := range m.requests[min(n, len(m.requests)):] {
		if match(req) {
			return req, true
		}
	}
	return modelRequest{}, false
}

func (m *fakeModel) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

// codexRole is a project with one Codex role, away from everything of the user's.
type codexRole struct {
	t                  *testing.T
	base, project, bin string
	env                []string
	model              *fakeModel
}

func newCodexRole(t *testing.T) *codexRole {
	t.Helper()
	codex, err := exec.LookPath("codex")
	if err != nil {
		t.Skip("codex is not on PATH")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &codexRole{t: t, base: base, project: filepath.Join(base, "app"), bin: filepath.Join(base, "bin"), model: newFakeModel(t)}
	home, codexHome := filepath.Join(base, "home"), filepath.Join(base, "codex")
	for _, dir := range []string{c.project, c.bin, home, codexHome} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{"codex": codex, "orai": binary} {
		if err := os.Symlink(target, filepath.Join(c.bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	c.env = []string{"PATH=" + c.bin + ":/usr/bin:/bin", "HOME=" + home, "CODEX_HOME=" + codexHome,
		"TERM=xterm-256color", "LANG=en_US.UTF-8", "SHELL=/bin/sh"}
	c.write(filepath.Join(codexHome, "config.toml"), fmt.Sprintf(`model = "gpt-5.1-codex"
model_provider = "fake"
approval_policy = "never"
sandbox_mode = "workspace-write"
check_for_update_on_startup = false

[model_providers.fake]
name = "fake"
base_url = "%s/v1"
wire_api = "responses"

[projects.%q]
trust_level = "trusted"

[analytics]
enabled = false

[features]
plugins = false # Codex would fetch its plugin catalog from the network
`, c.model.URL, c.project))
	c.write(filepath.Join(c.project, "orai.toml"), "schema = 2\n\n[roles.lead]\nprovider = \"codex\"\n")
	c.run("git", "init", "-q", "-b", "trunk")
	c.run("orai", "setup", "--no-tools")
	t.Cleanup(func() {
		for pid := range c.processes() {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	return c
}

func (c *codexRole) write(path, text string) {
	c.t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		c.t.Fatal(err)
	}
}

func (c *codexRole) command(name string, args ...string) *exec.Cmd {
	path := filepath.Join(c.bin, name)
	if _, err := os.Stat(path); err != nil {
		path = name
	}
	cmd := exec.Command(path, args...)
	cmd.Dir, cmd.Env = c.project, c.env
	return cmd
}

func (c *codexRole) run(name string, args ...string) string {
	c.t.Helper()
	out, err := c.command(name, args...).CombinedOutput()
	if err != nil {
		c.t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

// processes are the running processes that carry this test's folder in their arguments or
// environment, by PID.
func (c *codexRole) processes() map[int]string {
	out, _ := exec.Command("ps", "-axEww", "-o", "pid=,command=").Output()
	found := map[int]string{}
	for _, line := range strings.Split(string(out), "\n") {
		pid, command, _ := strings.Cut(strings.TrimSpace(line), " ")
		if n, err := strconv.Atoi(pid); err == nil && n != os.Getpid() && strings.Contains(command, c.base) {
			found[n] = command
		}
	}
	return found
}

// record is one of the role's state files, such as "lead.json"; nil when it is not there.
func (c *codexRole) record(name string) map[string]any {
	data, err := os.ReadFile(filepath.Join(c.project, ".orai", "roles", name))
	if err != nil {
		return nil
	}
	var value map[string]any
	_ = json.Unmarshal(data, &value)
	return value
}

func (c *codexRole) wait(term *terminal, what string, done func() bool) {
	c.t.Helper()
	for end := time.Now().Add(waitLimit); !done(); {
		if term.ended(100*time.Millisecond) && !done() {
			c.t.Fatalf("Codex ended (%v) before: %s\n%s", term.err, what, term.last())
		}
		if time.Now().After(end) {
			c.t.Fatalf("not within %s: %s\n%s", waitLimit, what, term.last())
		}
	}
}

// submit types a line and sends it until done. Codex takes keys that come in one burst as
// pasted text, whose Enter is a line break, so Enter follows once the line is shown.
func (c *codexRole) submit(term *terminal, line, what string, done func() bool) {
	c.t.Helper()
	var next time.Time
	c.wait(term, what, func() bool {
		if done() {
			return true
		}
		if now := time.Now(); now.After(next) {
			next = now.Add(5 * time.Second)
			term.keys("\x15" + line) // ^U clears what an earlier try left
			term.ended(300 * time.Millisecond)
			term.keys("\r")
		}
		return false
	})
}

// start opens the role and waits until its conversation is recorded.
func (c *codexRole) start() *terminal {
	c.t.Helper()
	term := startTerminal(c.t, c.command("orai", "lead"))
	trusted := false
	var next time.Time
	c.wait(term, "the SessionStart hook records the conversation", func() bool {
		// Codex can drop a key that comes right after the menu is drawn, and Enter would then
		// choose "Review hooks", so Enter waits until the choice is shown.
		if screen, now := term.text(), time.Now(); !trusted && strings.Contains(screen, "›2.Trustallandcontinue") {
			trusted = true
			term.keys("\r")
		} else if !trusted && strings.Contains(screen, "Trustallandcontinue") && now.After(next) {
			next = now.Add(time.Second)
			term.keys("2")
		}
		state := c.record("lead.json")
		return state["status"] == "running" && state["captured_at"] != nil
	})
	return term
}

// stop leaves Codex as a person does and checks that nothing of the run is left.
func (c *codexRole) stop(term *terminal) {
	c.t.Helper()
	for end := time.Now().Add(waitLimit); !term.ended(time.Second); term.keys("\x03") {
		if time.Now().After(end) {
			c.t.Fatalf("Codex did not end on Ctrl-C\n%s", term.last())
		}
	}
	if term.err != nil {
		c.t.Errorf("the run ended with %v\n%s", term.err, term.last())
	}
	if state := c.record("lead.json"); state["status"] != "stopped" {
		c.t.Errorf("the role is %v after its run", state["status"])
	}
	left := c.processes()
	for end := time.Now().Add(5 * time.Second); len(left) > 0 && time.Now().Before(end); left = c.processes() {
		time.Sleep(100 * time.Millisecond)
	}
	for pid, command := range left {
		c.t.Errorf("process %d outlived the role's run: %.200s", pid, command)
	}
}

var identity = regexp.MustCompile(`role=(.*?); me=(.*?); project=(.*?); nonce=(.*?);`)

// checkIdentity has the model run a command and checks whose session it ran in.
func (c *codexRole) checkIdentity(term *terminal, when string) {
	c.t.Helper()
	from := c.model.count()
	var got []string
	c.submit(term, askEnv+" "+when, "a command runs "+when, func() bool {
		req, ok := c.model.after(from, func(r modelRequest) bool { return identity.MatchString(r.output) })
		got = identity.FindStringSubmatch(req.output)
		return ok
	})
	if nonce := c.record("lead.json")["nonce"]; got[1] != "lead" || got[2] != "lead" || got[3] != c.project || got[4] != nonce {
		c.t.Errorf("%s: a command ran as role %q (%q) of %q in run %q; the run is %v", when, got[1], got[2], got[3], got[4], nonce)
	}
}

// checkNotice sends the role a message and waits for its notice in the conversation.
func (c *codexRole) checkNotice(term *terminal, when string) {
	c.t.Helper()
	from := c.model.count()
	var sent struct{ ID string }
	if err := json.Unmarshal([]byte(c.run("orai", "send", "lead", "ping "+when, "--as", "user", "--kind", "question", "--json")), &sent); err != nil {
		c.t.Fatal(err)
	}
	c.wait(term, "codex queue brings the notice into the conversation "+when, func() bool {
		_, ok := c.model.after(from, func(r modelRequest) bool {
			return strings.Contains(r.user, "오라이: 새 메시지") && strings.Contains(r.user, mail.ShortID(sent.ID))
		})
		return ok
	})
}

func (c *codexRole) session() string {
	c.t.Helper()
	state := c.record("lead.json")
	id, _ := state["session_id"].(string)
	transcript, _ := state["transcript"].(string)
	if info, err := os.Stat(transcript); id == "" || err != nil || !info.Mode().IsRegular() || !strings.Contains(transcript, id) {
		c.t.Fatalf("recorded conversation %q with transcript %q (%v)", id, transcript, err)
	}
	return id
}

func TestRoleSessionInRealCodex(t *testing.T) {
	if os.Getenv("ORAI_REAL_CODEX") == "" {
		t.Skip("`mise run compat` runs this")
	}
	c := newCodexRole(t)
	t.Log(strings.TrimSpace(c.run("codex", "--version")))
	step := func(name string) {
		if t.Failed() {
			t.FailNow()
		}
		t.Log("ok: " + name)
	}

	term := c.start()
	c.wait(term, "the first prompt reaches the model", func() bool {
		_, ok := c.model.after(0, func(r modelRequest) bool { return strings.Contains(r.user, "Orai 역할 세션 · lead · app") })
		return ok
	})
	first := c.session()
	c.checkIdentity(term, "in a new conversation")
	step("new conversation: arguments, SessionStart hook, identity")

	c.checkNotice(term, "in a new conversation")
	step("codex queue delivers a notice")

	from := c.model.count()
	c.submit(term, askHang, "a turn is running", func() bool {
		_, ok := c.model.after(from, func(r modelRequest) bool { return strings.Contains(r.user, askHang) })
		return ok
	})
	term.keys("\x1b")
	c.wait(term, "the Interrupt hook records the cut turn", func() bool { return c.record("lead.turn.json")["event"] == "Interrupt" })
	c.checkIdentity(term, "after Esc")
	c.wait(term, "the Stop hook clears the cut turn", func() bool { return c.record("lead.turn.json") == nil })
	step("Interrupt and Stop hooks")

	banners := strings.Count(term.text(), "OpenAICodex")
	c.submit(term, "/clear", "/clear opens a new conversation", func() bool {
		return strings.Count(term.text(), "OpenAICodex") > banners
	})
	// Codex runs the SessionStart hook with the new conversation's first turn.
	c.checkIdentity(term, "after /clear")
	second := c.session()
	if second == first {
		t.Fatalf("still recorded as %s after /clear", first)
	}
	c.checkNotice(term, "after /clear")
	step("/clear: new conversation, same run and identity, notices follow")

	c.stop(term)
	nonce := c.record("lead.json")["nonce"]
	step("the run ends and leaves no process")

	from = c.model.count()
	term = c.start()
	c.wait(term, "the resumed conversation holds what was said before", func() bool {
		_, ok := c.model.after(from, func(r modelRequest) bool {
			return strings.Contains(r.user, "Orai 역할 세션 재개 · lead · app") && strings.Contains(r.all, "after /clear")
		})
		return ok
	})
	if id := c.session(); id != second {
		t.Errorf("resumed %s, not %s", id, second)
	}
	if c.record("lead.json")["nonce"] == nonce {
		t.Error("the resumed run kept the old run's nonce")
	}
	c.checkIdentity(term, "after resuming")
	c.checkNotice(term, "after resuming")
	c.stop(term)
	step("resume: same conversation, new run's identity")
}
