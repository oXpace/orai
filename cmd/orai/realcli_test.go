package main

import (
	"encoding/json"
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

// What the contract tests of the real Codex and Claude Code share: a project with one
// role, away from everything of the user's, and what its fake model was asked.

// waitLimit ends a wait for a CLI; a passing run waits far less.
const waitLimit = 30 * time.Second

// modelRequest is one request for the role's conversation: the whole input, the user
// text since the model last said anything, and the last command's output.
type modelRequest struct{ all, user, output string }

// Words of a prompt that tell the fake model what to do: run identityCmd, never answer,
// open the mail and say no more.
const (
	askEnv      = "CHECK-ENV"
	askHang     = "HANG-HERE"
	askOpen     = "OPEN-MAIL"
	identityCmd = `echo "role=$ORAI_ROLE; me=$AM_ME; project=$ORAI_PROJECT; nonce=$ORAI_RUN_NONCE;"`
)

// asked is what the last of those words in text wants: a command to run, or no answer. A
// cut turn leaves its message without an answer, so the last one counts. at is its place.
func asked(text string) (command string, hang bool, at int) {
	at = -1
	for word, run := range map[string]string{askEnv: identityCmd, askOpen: "orai inbox --all", askHang: ""} {
		if i := strings.LastIndex(text, word); i > at {
			at, command, hang = i, run, word == askHang
		}
	}
	return command, hang, at
}

// requestLog keeps what a fake model was asked.
type requestLog struct {
	mu       sync.Mutex
	requests []modelRequest
}

func (m *requestLog) add(req modelRequest) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests = append(m.requests, req)
}

// after returns the first request from number n on that match accepts.
func (m *requestLog) after(n int, match func(modelRequest) bool) (modelRequest, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, req := range m.requests[min(n, len(m.requests)):] {
		if match(req) {
			return req, true
		}
	}
	return modelRequest{}, false
}

func (m *requestLog) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.requests)
}

// realRole is a project whose role lead runs in a real CLI.
type realRole struct {
	t                  *testing.T
	cli, provider      string // "Codex", "codex"
	base, project, bin string
	env                []string
	model              *requestLog
}

func newRealRole(t *testing.T, cli, provider, path string) *realRole {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &realRole{t: t, cli: cli, provider: provider, base: base,
		project: filepath.Join(base, "app"), bin: filepath.Join(base, "bin")}
	home := filepath.Join(base, "home")
	for _, dir := range []string{c.project, c.bin, home} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{provider: path, "orai": binary} {
		if err := os.Symlink(target, filepath.Join(c.bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	c.env = []string{"PATH=" + c.bin + ":/usr/bin:/bin", "HOME=" + home,
		"TERM=xterm-256color", "LANG=en_US.UTF-8", "SHELL=/bin/sh"}
	return c
}

// setup makes the project, and has the test's end kill what is left of the run.
func (c *realRole) setup() {
	c.t.Helper()
	c.write(filepath.Join(c.project, "orai.toml"), "schema = 2\n\n[roles.lead]\nprovider = \""+c.provider+"\"\n")
	c.run("git", "init", "-q", "-b", "trunk")
	c.run("orai", "setup", "--no-tools")
	c.t.Cleanup(func() {
		for pid := range c.processes() {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
}

func (c *realRole) write(path, text string) {
	c.t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		c.t.Fatal(err)
	}
}

func (c *realRole) command(name string, args ...string) *exec.Cmd {
	path := filepath.Join(c.bin, name)
	if _, err := os.Stat(path); err != nil {
		path = name
	}
	cmd := exec.Command(path, args...)
	cmd.Dir, cmd.Env = c.project, c.env
	return cmd
}

func (c *realRole) run(name string, args ...string) string {
	c.t.Helper()
	out, err := c.command(name, args...).CombinedOutput()
	if err != nil {
		c.t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

// processes are the running processes that carry this test's folder in their arguments or
// environment, by PID.
func (c *realRole) processes() map[int]string {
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
func (c *realRole) record(name string) map[string]any {
	data, err := os.ReadFile(filepath.Join(c.project, ".orai", "roles", name))
	if err != nil {
		return nil
	}
	var value map[string]any
	_ = json.Unmarshal(data, &value)
	return value
}

func (c *realRole) wait(term *terminal, what string, done func() bool) {
	c.t.Helper()
	for end := time.Now().Add(waitLimit); !done(); {
		if term.ended(100*time.Millisecond) && !done() {
			c.t.Fatalf(c.cli+" ended (%v) before: %s\n%s", term.err, what, term.last())
		}
		if time.Now().After(end) {
			c.t.Fatalf("not within %s: %s\n%s", waitLimit, what, term.last())
		}
	}
}

// submit types a line and sends it until done. A burst of keys can be
// taken as pasted text, whose Enter is a line break, so Enter follows once the line is shown.
func (c *realRole) submit(term *terminal, line, what string, done func() bool) {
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

// interrupt presses Ctrl-C; Claude Code ends on a second one that follows at once.
func (c *realRole) interrupt(term *terminal) {
	term.keys("\x03")
	if c.provider == "claude" && !term.ended(200*time.Millisecond) {
		term.keys("\x03")
	}
}

// stop leaves the CLI as a person does and checks that nothing of the run is left.
func (c *realRole) stop(term *terminal) {
	c.t.Helper()
	for end := time.Now().Add(waitLimit); !term.ended(time.Second); c.interrupt(term) {
		if time.Now().After(end) {
			c.t.Fatalf(c.cli+" did not end on Ctrl-C\n%s", term.last())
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
func (c *realRole) checkIdentity(term *terminal, when string) {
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
func (c *realRole) checkNotice(term *terminal, when string) {
	c.t.Helper()
	from := c.model.count()
	var sent struct{ ID string }
	if err := json.Unmarshal([]byte(c.run("orai", "send", "lead", "ping "+when, "--as", "user", "--kind", "question", "--json")), &sent); err != nil {
		c.t.Fatal(err)
	}
	c.wait(term, "the notice comes into the conversation "+when, func() bool {
		_, ok := c.model.after(from, func(r modelRequest) bool {
			return strings.Contains(r.user, "새 메시지") && strings.Contains(r.user, mail.ShortID(sent.ID))
		})
		return ok
	})
}

// checkReminder has the model open its mail and end the turn without a word to who asked:
// the Stop hook keeps the turn going once, and the next Stop ends it.
func (c *realRole) checkReminder(term *terminal) {
	c.t.Helper()
	const head = "열어 보고 답하지 않은 요청"
	reminded := func(r modelRequest) bool { return strings.Contains(r.user, head) }
	from := c.model.count()
	c.submit(term, askOpen, "the Stop hook keeps the turn going with the unanswered requests", func() bool {
		_, ok := c.model.after(from, reminded)
		return ok
	})
	if len(c.record("lead.reminded.json")) == 0 {
		c.t.Error("the reminder left no record")
	}
	term.ended(3 * time.Second) // time for a turn that does not end to come back
	c.checkIdentity(term, "after the reminder")
	term.ended(3 * time.Second)
	c.model.mu.Lock()
	defer c.model.mu.Unlock()
	count := 0
	for _, r := range c.model.requests[from:] {
		if reminded(r) {
			count++
		}
	}
	if count != 1 {
		c.t.Errorf("the reminder reached the model %d times, not once", count)
	}
}

func (c *realRole) session() string {
	c.t.Helper()
	state := c.record("lead.json")
	id, _ := state["session_id"].(string)
	transcript, _ := state["transcript"].(string)
	if info, err := os.Stat(transcript); id == "" || err != nil || !info.Mode().IsRegular() || !strings.Contains(transcript, id) {
		c.t.Fatalf("recorded conversation %q with transcript %q (%v)", id, transcript, err)
	}
	return id
}
