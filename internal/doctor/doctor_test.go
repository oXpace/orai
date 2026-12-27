package doctor

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRenderListsFixesInOrderAndKeepsOptionalApart(t *testing.T) {
	checks := []Check{
		New("project", Healthy, "orai.toml is valid", ""),
		New("tool.codex", Blocked, "codex is not on PATH", InstallCodex).WithCore(),
		New("codegraph", Blocked, "codegraph status failed: env: node: No such file or directory", ""),
		New("mail", NotConfigured, "no roles in orai.toml yet", "add a role"),
		New("role.dev", Degraded, "missing role worktree: .worktrees/dev", "`git worktree add .worktrees/dev`"),
		New("shelf.search", NotChecked, "search itself was not run", "`orai doctor --deep`"),
	}
	var out bytes.Buffer
	code := Render(&out, checks, true, "Status")
	text := out.String()
	if code != ExitBlocked {
		t.Fatalf("exit code %d", code)
	}
	for _, want := range []string{
		"  ✓ project       orai.toml is valid\n",
		"  ✗ tool.codex    blocked: codex is not on PATH\n",
		"  - mail          not-configured: no roles in orai.toml yet\n",
		// A problem without a known fix still counts and still gets a step.
		"Status: blocked (3 to fix)\n",
		"Next steps:\n  1. tool.codex: Install Codex CLI",
		"  2. codegraph: No automatic fix is known.",
		"  3. role.dev: `git worktree add .worktrees/dev`\n",
		"Optional:\n  - mail: add a role\n  - shelf.search: `orai doctor --deep`\n",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("output lacks %q:\n%s", want, text)
		}
	}

	out.Reset()
	Render(&out, checks, false, "Diagnosis")
	if text := out.String(); strings.Contains(text, "project") || !strings.Contains(text, "✗ tool.codex") ||
		!strings.Contains(text, "Diagnosis: blocked (3 to fix)") {
		t.Fatalf("problems-only output:\n%s", text)
	}

	out.Reset()
	if code := Render(&out, checks[:1], false, "Diagnosis"); code != ExitOK || out.String() != "Diagnosis: healthy\n" {
		t.Fatalf("healthy: %d %q", code, out.String())
	}
}

// A project that uses Orai has no docs/ from this repository, so a hint must be a
// command or a full URL.
func TestInstallHintsAreCommands(t *testing.T) {
	for _, hint := range []string{InstallCodex, InstallClaude, InstallQMD, InstallCodegraph} {
		if !strings.Contains(hint, "`") || strings.Contains(hint, "(docs/") {
			t.Errorf("hint is not actionable on its own: %s", hint)
		}
	}
}

func TestAtLeastComparesNumerically(t *testing.T) {
	for _, c := range []struct {
		v    string
		want bool
	}{{"2.1.347", true}, {"2.1.335", true}, {"2.1.99", false}, {"2.1.334", false}, {"3.0.0", true}, {"", true}} {
		if got := AtLeast(c.v, ClaudeTurnHooks); got != c.want {
			t.Errorf("%q: %v", c.v, got)
		}
	}
}

// Codex before 0.178.0 may not restore the project folder that Orai no longer passes on
// resume.
func TestOldCodexIsDegraded(t *testing.T) {
	for _, c := range []struct {
		version string
		want    string
	}{{"0.177.4", Degraded}, {"0.178.0", Healthy}, {"0.179.0", Healthy}} {
		dir := t.TempDir()
		script := "#!/bin/sh\necho 'codex-cli " + c.version + " --thread --message SESSION_ID --add-dir --no-daemon Logged in'\n"
		if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir)
		got := ToolChecks(map[string]bool{"codex": true})[0]
		if got.Status != c.want {
			t.Errorf("%s: %s %s", c.version, got.Status, got.Reason)
		}
		if c.want == Degraded && got.NextAction != "Upgrade Codex to "+CodexResumeRoots+" or later" {
			t.Errorf("%s: next action %q", c.version, got.NextAction)
		}
	}
}

// A tool that does not answer is an error, not empty help text (#196).
func TestOutputReportsATimeout(t *testing.T) {
	saved := outputLimit
	t.Cleanup(func() { outputLimit = saved })
	outputLimit = 200 * time.Millisecond
	if out, err := Output("sh", "-c", "echo part; sleep 5"); err == nil || !strings.Contains(err.Error(), "timed out") || out != "part\n" {
		t.Fatalf("%q %v", out, err)
	}
	outputLimit = saved
	if out, err := Output("sh", "-c", "echo help; exit 2"); err != nil || out != "help\n" {
		t.Fatalf("%q %v", out, err)
	}
}
