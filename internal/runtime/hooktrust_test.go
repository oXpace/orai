package runtime

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/state"
)

// hooksList is a hooks/list result shaped as Codex 0.177.3 answered it (2026-12-12),
// with another hook of the person's beside Orai's.
func hooksList(dir, status string) []byte {
	return []byte(`{"data":[{"cwd":"` + dir + `","hooks":[
{"eventName":"sessionStart","command":"echo mine","trustStatus":"untrusted"},
{"key":"/<session-flags>/config.toml:session_start:0:0","eventName":"sessionStart","handlerType":"command",
 "command":` + jsonQuote(hookCommand) + `,"source":"sessionFlags","trustStatus":"` + status + `"}],
"warnings":[],"errors":[]}]}`)
}

func jsonQuote(s string) string { return string(state.JSONBytes(s)[:len(state.JSONBytes(s))-1]) }

func TestOraiHookStatusReadsOnlyOraisHook(t *testing.T) {
	for _, status := range []string{"trusted", "managed", "untrusted", "modified"} {
		if got, err := oraiHookStatus(hooksList("/p", status), "/p"); err != nil || got.Session != status || got.Turn != "" {
			t.Fatalf("%s: %+v %v", status, got, err)
		}
	}
	// The only entry is read even when Codex reports another spelling of the folder.
	if got, _ := oraiHookStatus(hooksList("/private/p", "trusted"), "/p"); got.Session != "trusted" {
		t.Fatalf("single entry: %+v", got)
	}
	for name, result := range map[string]string{
		"no orai hook":   `{"data":[{"cwd":"/p","hooks":[{"eventName":"sessionStart","command":"echo mine","trustStatus":"trusted"}]}]}`,
		"other status":   strings.Replace(string(hooksList("/p", "trusted")), `"trusted"`, `"later"`, 1),
		"not json":       `{`,
		"no such folder": `{"data":[{"cwd":"/a","hooks":[]},{"cwd":"/b","hooks":[]}]}`,
	} {
		if got, err := oraiHookStatus([]byte(result), "/p"); err == nil {
			t.Fatalf("%s: proved %+v", name, got)
		}
	}
}

// Turn is the worse of the two turn hooks', and empty until both are in the file.
func TestOraiHookStatusReadsTheTurnHooks(t *testing.T) {
	list := func(interrupt, stop string) []byte {
		entry := func(event, status string) string {
			if status == "" {
				return ""
			}
			return `,{"eventName":"` + event + `","command":` + jsonQuote(hookCommand) + `,"trustStatus":"` + status + `"}`
		}
		return []byte(`{"data":[{"cwd":"/p","hooks":[{"eventName":"stop","command":"echo mine","trustStatus":"untrusted"},
{"eventName":"sessionStart","command":` + jsonQuote(hookCommand) + `,"trustStatus":"trusted"}` + entry("interrupt", interrupt) + entry("stop", stop) + `]}]}`)
	}
	for _, tc := range [][3]string{
		{"trusted", "trusted", "trusted"}, {"trusted", "untrusted", "untrusted"}, {"modified", "trusted", "modified"},
		{"trusted", "", ""}, {"", "trusted", ""}, {"", "", ""},
	} {
		got, err := oraiHookStatus(list(tc[0], tc[1]), "/p")
		if err != nil || got.Session != "trusted" || got.Turn != tc[2] {
			t.Fatalf("%v: %+v %v", tc, got, err)
		}
	}
}

func TestCaptureRecordsTheHookRun(t *testing.T) {
	f := newFixture(t)
	f.state(t, nil)
	if _, err := f.capture(t, f.event(nil), "run-one", "lead"); err != nil {
		t.Fatal(err)
	}
	run := lastHookRun(f.p, "lead")
	if !run.Valid || time.Since(run.At) > time.Minute || run.Orai == "" {
		t.Fatalf("hook run: %+v", run)
	}
}

func TestHookTrustCheck(t *testing.T) {
	f := newFixture(t)
	// A Codex role that never ran here is not probed.
	called := false
	CodexHookTrust = func(string) (HookTrust, error) { called = true; return HookTrust{"trusted", "trusted"}, nil }
	t.Cleanup(func() {
		CodexHookTrust = func(string) (HookTrust, error) { return HookTrust{}, errors.New("not probed in tests") }
	})
	c, ok := hookTrustCheck(f.p)
	if !ok || called || c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "no Codex role has run") {
		t.Fatalf("never ran: %+v called=%v", c, called)
	}

	f.state(t, nil)
	recordHookRun(f.files, "codex", time.Now().Add(-3*time.Minute))
	for status, want := range map[string]string{"trusted": doctor.Healthy, "untrusted": doctor.Degraded, "modified": doctor.Degraded} {
		CodexHookTrust = func(string) (HookTrust, error) { return HookTrust{status, "trusted"}, nil }
		c, _ := hookTrustCheck(f.p)
		if c.Status != want || !strings.Contains(c.Reason, "lead's last hook run 3m ago") {
			t.Fatalf("%s: %+v", status, c)
		}
		if want == doctor.Degraded && !strings.Contains(c.NextAction, "/hooks") {
			t.Fatalf("%s next: %+v", status, c)
		}
	}
	// A probe that fails says unknown and keeps the recorded time.
	CodexHookTrust = func(string) (HookTrust, error) {
		return HookTrust{}, errors.New("codex app-server did not answer within 5s")
	}
	c, _ = hookTrustCheck(f.p)
	if c.Status != doctor.NotChecked || !strings.Contains(c.Reason, "unknown") || !strings.Contains(c.Reason, "3m ago") ||
		c.Detail["trust_status"] != "unknown" {
		t.Fatalf("unknown: %+v", c)
	}
}

func TestStoppedCodexRoleShowsTheLastHookRun(t *testing.T) {
	f := newFixture(t)
	recordHookRun(f.files, "codex", time.Now().Add(-2*time.Hour))
	var out bytes.Buffer
	if err := StatusRole(f.p, "lead", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "알림    마지막 hook 실행 2시간 전 (신뢰 상태: orai doctor)") {
		t.Fatalf("status:\n%s", out.String())
	}
}

// openspec role-sessions "끊긴 턴 hook만 신뢰하지 않았다" / "아직 쓰지 않았다"
func TestHookTrustCheckNamesTheTurnHooks(t *testing.T) {
	f := newFixture(t)
	f.state(t, nil)
	recordHookRun(f.files, "codex", time.Now())
	t.Cleanup(func() {
		CodexHookTrust = func(string) (HookTrust, error) { return HookTrust{}, errors.New("not probed in tests") }
	})
	for turn, want := range map[string]string{"untrusted": "does not trust Orai's Interrupt and Stop", "": "does not hold its turn hooks yet"} {
		CodexHookTrust = func(string) (HookTrust, error) { return HookTrust{"trusted", turn}, nil }
		c, _ := hookTrustCheck(f.p)
		if c.Status != doctor.Degraded || !strings.Contains(c.Reason, want) || !strings.Contains(c.NextAction, "/hooks") {
			t.Fatalf("%q: %+v", turn, c)
		}
	}
}
