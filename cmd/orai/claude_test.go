package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The contract between a role session and the real Claude Code: what Orai passes to it, the
// hooks it runs, the environment it runs them and commands in, the channel. The model is a
// local server that plays the Messages API, and the home and config folder are empty but
// for a fake key, so it needs no login and touches neither ~/.claude nor a running Claude.
// Claude Code finds the Keychain tool on PATH; the one here records the call and refuses.
// Channels need the feature flags Claude Code fetches from the internet: without them the
// notices are not checked. `mise run compat` runs it (ORAI_REAL_CLAUDE=1); Claude Code is
// the user's own install.

const fakeKey = "sk-ant-api03-orai-contract-test-not-a-real-key"

// channelsOff is what Claude Code shows, without its spaces, when it drops the channel.
const channelsOff = "Channelsarenotcurrentlyavailable"

// fakeMessages plays the Messages API. The session's opening makes the model call
// channel_ready; askEnv and askHang are as in the Codex test.
type fakeMessages struct {
	*httptest.Server
	requestLog
}

func newFakeMessages(t *testing.T) *fakeMessages {
	m := &fakeMessages{}
	m.Server = httptest.NewServer(http.HandlerFunc(m.respond))
	t.Cleanup(m.Close)
	return m
}

func (m *fakeMessages) respond(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Model    string
		Stream   bool
		Messages []struct {
			Role    string
			Content json.RawMessage
		}
		Tools []struct{ Name string }
	}
	if r.Method != http.MethodPost || !strings.HasSuffix(r.URL.Path, "/v1/messages") || json.NewDecoder(r.Body).Decode(&body) != nil {
		http.NotFound(w, r)
		return
	}
	var req modelRequest
	for _, message := range body.Messages {
		req.all += string(message.Content) + "\n"
		if message.Role == "assistant" {
			req.user, req.output = "", ""
			continue
		}
		var blocks []struct {
			Type, Text string
			Content    json.RawMessage
		}
		if json.Unmarshal(message.Content, &blocks) != nil {
			var text string
			_ = json.Unmarshal(message.Content, &text)
			req.user += text + "\n"
		}
		for _, block := range blocks {
			if block.Type == "tool_result" {
				req.output += string(block.Content)
			} else {
				req.user += block.Text + "\n"
			}
		}
	}
	role := false // Claude Code also asks for titles and the like, without the tools
	for _, tool := range body.Tools {
		role = role || tool.Name == "Bash"
	}
	if role {
		m.add(req)
	}
	block := map[string]any{"type": "text", "text": ""}
	delta, stop := map[string]any{"type": "text_delta", "text": "ok"}, "end_turn"
	command, hang, at := asked(req.user)
	opening := strings.LastIndex(req.user, "Orai 역할 세션")
	id := strconv.FormatInt(time.Now().UnixNano(), 36)
	call := func(name, input string) {
		block = map[string]any{"type": "tool_use", "id": "toolu_" + id, "name": name, "input": map[string]any{}}
		delta, stop = map[string]any{"type": "input_json_delta", "partial_json": input}, "tool_use"
	}
	switch {
	case !role:
	case hang && at > opening:
		<-r.Context().Done()
		return
	case at > opening:
		input, _ := json.Marshal(map[string]any{"command": command, "description": "Run it"})
		call("Bash", string(input))
	case opening >= 0:
		call("mcp__orai__channel_ready", "{}")
	}
	usage := map[string]any{"input_tokens": 1, "output_tokens": 1}
	message := map[string]any{"id": "msg_" + id, "type": "message", "role": "assistant", "model": body.Model,
		"content": []any{}, "stop_reason": nil, "stop_sequence": nil, "usage": usage}
	if !body.Stream {
		message["content"], message["stop_reason"] = []any{map[string]any{"type": "text", "text": "ok"}}, "end_turn"
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(message)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	for _, event := range []map[string]any{
		{"type": "message_start", "message": message},
		{"type": "content_block_start", "index": 0, "content_block": block},
		{"type": "content_block_delta", "index": 0, "delta": delta},
		{"type": "content_block_stop", "index": 0},
		{"type": "message_delta", "delta": map[string]any{"stop_reason": stop, "stop_sequence": nil}, "usage": usage},
		{"type": "message_stop"},
	} {
		data, _ := json.Marshal(event)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event["type"], data)
	}
}

// claudeRole is a project with one Claude role, away from everything of the user's.
type claudeRole struct{ *realRole }

func newClaudeRole(t *testing.T) *claudeRole {
	t.Helper()
	claude, err := exec.LookPath("claude")
	if err != nil {
		t.Skip("claude is not on PATH")
	}
	c := &claudeRole{newRealRole(t, "Claude Code", "claude", claude)}
	model := newFakeMessages(t)
	c.model = &model.requestLog
	config := filepath.Join(c.base, "claude")
	if err := os.Mkdir(config, 0o755); err != nil {
		t.Fatal(err)
	}
	// CLAUDE_CONFIG_DIR also names a Keychain entry of its own, should the tool be reached.
	c.env = append(c.env, "CLAUDE_CONFIG_DIR="+config, "ANTHROPIC_API_KEY="+fakeKey, "ANTHROPIC_BASE_URL="+model.URL,
		"DISABLE_UPDATES=1", "CLAUDE_CODE_CERT_STORE=bundled", "CLAUDE_CODE_TMPDIR="+c.base)
	c.write(filepath.Join(c.bin, "security"), "#!/bin/sh\necho \"$1\" >>\""+c.keychainLog()+"\"\nexit 44\n")
	if err := os.Chmod(filepath.Join(c.bin, "security"), 0o755); err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]any{"hasCompletedOnboarding": true, "theme": "dark",
		"customApiKeyResponses": map[string]any{"approved": []string{fakeKey[len(fakeKey)-20:]}, "rejected": []string{}},
		"projects":              map[string]any{c.project: map[string]any{"hasTrustDialogAccepted": true}}})
	c.write(filepath.Join(config, ".claude.json"), string(state))
	c.write(filepath.Join(config, "settings.json"),
		`{"permissions": {"defaultMode": "default", "allow": ["mcp__orai__channel_ready", "Bash"]}}`)
	c.setup()
	return c
}

func (c *claudeRole) keychainLog() string { return filepath.Join(c.base, "keychain.log") }

// start opens the role and waits until its conversation is recorded.
func (c *claudeRole) start() *terminal {
	c.t.Helper()
	term := startTerminal(c.t, c.command("orai", "lead"))
	var next time.Time
	c.wait(term, "the SessionStart hook records the conversation", func() bool {
		// The confirmation of a development channel; its first choice goes on.
		if now := time.Now(); strings.Contains(term.text(), "developmentchannel") && c.record("lead.json")["captured_at"] == nil && now.After(next) {
			next = now.Add(2 * time.Second)
			term.ended(300 * time.Millisecond)
			term.keys("\r")
		}
		state := c.record("lead.json")
		return state["status"] == "running" && state["captured_at"] != nil
	})
	return term
}

func TestRoleSessionInRealClaude(t *testing.T) {
	if os.Getenv("ORAI_REAL_CLAUDE") == "" {
		t.Skip("`mise run compat` runs this")
	}
	c := newClaudeRole(t)
	t.Log(strings.TrimSpace(c.run("claude", "--version")))
	step := func(name string) {
		if t.Failed() {
			t.FailNow()
		}
		t.Log("ok: " + name)
	}

	term := c.start()
	// On macOS Claude Code asks the Keychain at its start: a run that did not ask this
	// test's tool may have found the real one.
	if _, err := os.Stat(c.keychainLog()); runtime.GOOS == "darwin" && err != nil {
		t.Fatal("Claude Code did not call the test's Keychain tool; stopping before it could reach the user's")
	}
	c.wait(term, "the first prompt reaches the model", func() bool {
		_, ok := c.model.after(0, func(r modelRequest) bool { return strings.Contains(r.user, "Orai 역할 세션 · lead · app") })
		return ok
	})
	c.wait(term, "the channel is ready", func() bool { return c.record("lead.channel.json")["ready"] == true })
	first := c.session()
	c.checkIdentity(term, "in a new conversation")
	step("new conversation: arguments, SessionStart hook, identity, channel_ready")

	channels := !strings.Contains(term.text(), channelsOff)
	notice := func(when string) {
		if channels {
			c.checkNotice(term, when)
			step("the channel delivers a notice " + when)
		}
	}
	if !channels {
		t.Log("! NOT CHECKED: Claude Code dropped the channel (no feature flags: network?), so nothing is known about notices")
	}
	notice("in a new conversation")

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

	nonce := c.record("lead.json")["nonce"]
	c.submit(term, "/clear", "/clear opens a new conversation", func() bool { return c.record("lead.json")["session_id"] != first })
	c.checkIdentity(term, "after /clear")
	second := c.session()
	if c.record("lead.json")["nonce"] != nonce {
		t.Error("/clear changed the run's nonce")
	}
	step("/clear: new conversation, same run and identity")
	notice("after /clear")

	c.stop(term)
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
	c.wait(term, "the channel is ready again", func() bool { return c.record("lead.channel.json")["ready"] == true })
	c.checkIdentity(term, "after resuming")
	step("resume: same conversation, new run's identity")
	notice("after resuming")

	if !channels {
		c.run("orai", "send", "lead", "ping", "--as", "user", "--kind", "question")
	}
	c.checkReminder(term)
	step("the Stop hook keeps a turn going once for unanswered requests")
	c.stop(term)
}

// Each of these variables makes Claude Code drop the channel without telling it: Orai must
// know them, and say that no notice comes. A failure here means Claude Code reads them
// differently now (providers.ChannelsOffBy).
func TestChannelsOffInRealClaude(t *testing.T) {
	if os.Getenv("ORAI_REAL_CLAUDE") == "" {
		t.Skip("`mise run compat` runs this")
	}
	for _, off := range []string{"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=0", "DISABLE_TELEMETRY=0",
		"DO_NOT_TRACK=1", "CLAUDE_CODE_DISABLE_FEATURE_FLAGS=1", "DISABLE_GROWTHBOOK=1"} {
		t.Run(off, func(t *testing.T) {
			t.Parallel()
			c := newClaudeRole(t)
			c.env = append(c.env, off)
			term := c.start()
			name, _, _ := strings.Cut(off, "=")
			c.wait(term, "Claude Code drops the channel", func() bool { return strings.Contains(term.text(), channelsOff) })
			c.wait(term, "the channel records why", func() bool { return c.record("lead.channel.json")["off_by"] == name })
			if status := c.run("orai", "status", "lead"); !strings.Contains(status, "Claude Code가 알림을 받지 않음: "+name) {
				t.Errorf("status:\n%s", status)
			}
			c.stop(term)
		})
	}
}
