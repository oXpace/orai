package shelf

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// 시나리오: 내부 명령은 보이지 않는다
func TestRunCommandDoesNotEchoTheCommand(t *testing.T) {
	var out bytes.Buffer
	s := &Settings{Project: &project.Project{Root: t.TempDir()}}
	if _, err := runCommand(&out, []string{"true"}, s, true); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "+ true") {
		t.Fatalf("echoed: %q", out.String())
	}
	if _, err := runCommand(&out, []string{"false"}, s, true); err == nil || !strings.Contains(err.Error(), "false") {
		t.Fatalf("a failure names the command: %v", err)
	}
}

func TestSetupStepKeepsTheLifecycleOutputOutOfSetup(t *testing.T) {
	saved := lifecycleCall
	t.Cleanup(func() { lifecycleCall = saved })
	var wrote bool
	lifecycleCall = func(_ *project.Project, _ string, out io.Writer) error {
		_, _ = io.WriteString(out, "  healthy  shelf.server: port accepts connections\n")
		wrote = true
		return nil
	}
	p := qmdProjectForQuietTest(t)
	var out bytes.Buffer
	line := SetupStep(p, &out)
	if !wrote || strings.Contains(out.String(), "healthy") || !strings.HasPrefix(line, "shelf: ready") {
		t.Fatalf("line %q, out %q", line, out.String())
	}
}

func qmdProjectForQuietTest(t *testing.T) *project.Project {
	t.Helper()
	savedLook := lookPath
	t.Cleanup(func() { lookPath = savedLook })
	lookPath = func(string) (string, error) { return "/bin/true", nil }
	p := makeQMDProject(t, t.TempDir(), 18577)
	if err := os.WriteFile(filepath.Join(p.Root, "docs", "a.md"), []byte("# a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// 시나리오: 색인 때문에 QMD를 쓰면 알린다
func TestImplicitQMDIsPointedOut(t *testing.T) {
	healthy := []doctor.Check{doctor.New("shelf.server", doctor.Healthy, "", "")}
	c, ok := engineNotice(engineProject(t, "", "", true), healthy)
	if !ok || c.Status != doctor.Healthy || !strings.Contains(c.NextAction, `engine = "builtin"`) || !strings.Contains(c.NextAction, `engine = "qmd"`) {
		t.Fatalf("implicit QMD: %+v", c)
	}
	if _, ok := engineNotice(engineProject(t, "qmd", "", true), healthy); ok {
		t.Fatal("an engine written down needs no notice")
	}
	blocked := []doctor.Check{doctor.New("shelf", doctor.Blocked, "qmd is not on PATH", "")}
	if _, ok := engineNotice(engineProject(t, "", "", true), blocked); ok {
		t.Fatal("no notice beside a blocked shelf")
	}
}
