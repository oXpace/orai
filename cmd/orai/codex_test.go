package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The contract between a role session and the real Codex CLI: what Orai passes to it, the
// hooks it runs and the environment it runs them and commands in, `codex queue`. The
// model is a local server that plays the Responses API and the Codex home is empty, so
// it needs no login and touches neither ~/.codex nor a running Codex. `mise run compat`
// runs it (ORAI_REAL_CODEX=1); Codex is the user's own install.

// fakeModel plays the Responses API. A user message with askEnv makes the model run a
// command that prints the session's identity; one with askHang is never answered.
type fakeModel struct {
	*httptest.Server
	requestLog
}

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
		m.add(req)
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

// codexRole is a project with one Codex role, away from everything of the user's.
type codexRole struct{ *realRole }

func newCodexRole(t *testing.T) *codexRole {
	t.Helper()
	codex, err := exec.LookPath("codex")
	if err != nil {
		t.Skip("codex is not on PATH")
	}
	c := &codexRole{newRealRole(t, "Codex", "codex", codex)}
	model := newFakeModel(t)
	c.model = &model.requestLog
	codexHome := filepath.Join(c.base, "codex")
	if err := os.Mkdir(codexHome, 0o755); err != nil {
		t.Fatal(err)
	}
	c.env = append(c.env, "CODEX_HOME="+codexHome)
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
`, model.URL, c.project))
	c.setup()
	return c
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
