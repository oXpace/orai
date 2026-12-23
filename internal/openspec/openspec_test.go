package openspec_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
)

const declared = "schema = 2\nsession = \"orai\"\n\n[integrations.openspec]\n"

func writeProject(t *testing.T, text string) *project.Project {
	t.Helper()
	root := t.TempDir()
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	if err := os.WriteFile(filepath.Join(root, project.ConfigName), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// fakeOpenSpec puts a stand-in `openspec` first on PATH. It prints version for
// --version, records its arguments and OPENSPEC_TELEMETRY to calls.log, creates
// openspec/changes on init, and prints report on validate.
func fakeOpenSpec(t *testing.T, version, report string) string {
	t.Helper()
	bin := t.TempDir()
	script := `#!/bin/sh
echo "$* telemetry=${OPENSPEC_TELEMETRY:-unset}" >> "` + bin + `/calls.log"
case "$1" in
--version) echo "` + version + `" ;;
init) mkdir -p openspec/changes/archive openspec/specs
  case "$*" in *"--scope global"*) mkdir -p "$HOME/.claude/skills/openspec" "$HOME/.agents/skills/openspec" ;; esac ;;
validate) cat <<'JSON'
` + report + `
JSON
;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("OPENSPEC_TELEMETRY", "")
	t.Setenv("HOME", t.TempDir())
	return filepath.Join(bin, "calls.log")
}

func calls(t *testing.T, log string) string {
	t.Helper()
	data, _ := os.ReadFile(log)
	return string(data)
}

func TestNotDeclaredIsNotConfigured(t *testing.T) {
	p := writeProject(t, "schema = 2\nsession = \"orai\"\n")
	if checks := openspec.Diagnose(p, true); len(checks) != 1 || checks[0].Status != doctor.NotConfigured {
		t.Fatalf("%+v", checks)
	}
	if line := openspec.SetupStep(p); line != "openspec: not configured" {
		t.Fatal(line)
	}
}

func TestMissingBinaryBlocksDoctorAndSetupOnlySkips(t *testing.T) {
	p := writeProject(t, declared)
	t.Setenv("PATH", t.TempDir())
	checks := openspec.Diagnose(p, false)
	if len(checks) != 1 || checks[0].Status != doctor.Blocked || checks[0].NextAction != doctor.InstallOpenSpec {
		t.Fatalf("%+v", checks)
	}
	if line := openspec.SetupStep(p); !strings.HasPrefix(line, "openspec: skipped") || strings.Contains(line, "failed") {
		t.Fatal(line)
	}
}

// 시나리오: 처음 setup / 준비된 프로젝트의 진단
// Setup runs init once, with OpenSpec's skills in the user's folders and telemetry off;
// the next setup and the diagnosis see it as set up.
func TestSetupInitializesWithGlobalSkillsOnce(t *testing.T) {
	p := writeProject(t, declared)
	log := fakeOpenSpec(t, "2.1.1", `{"items": []}`)

	if line := openspec.SetupStep(p); !strings.HasPrefix(line, "openspec: set up") {
		t.Fatal(line)
	}
	got := calls(t, log)
	if !strings.Contains(got, "init --tools claude,codex --scope global") || !strings.Contains(got, "telemetry=0") {
		t.Fatalf("init was not run with global skills and with telemetry off:\n%s", got)
	}
	home, _ := os.UserHomeDir()
	for _, rel := range openspec.SkillDirs {
		if _, err := os.Stat(filepath.Join(home, rel)); err != nil {
			t.Errorf("no %s after setup", rel)
		}
	}
	if line := openspec.SetupStep(p); line != "openspec: already set up" {
		t.Fatal(line)
	}
	if n := strings.Count(calls(t, log), "init "); n != 1 {
		t.Fatalf("init ran %d times", n)
	}
	checks := openspec.Diagnose(p, false)
	if len(checks) != 2 || checks[0].Status != doctor.Healthy || checks[1].Status != doctor.NotChecked {
		t.Fatalf("%+v", checks)
	}
}

func TestTelemetryStaysWhenTheProjectTurnsItOn(t *testing.T) {
	p := writeProject(t, declared+"telemetry = true\n")
	log := fakeOpenSpec(t, "2.1.1", `{"items": []}`)
	openspec.SetupStep(p)
	if !strings.Contains(calls(t, log), "telemetry=unset") {
		t.Fatalf("telemetry was changed:\n%s", calls(t, log))
	}
}

func TestNotInitializedIsNotReady(t *testing.T) {
	p := writeProject(t, declared)
	fakeOpenSpec(t, "2.1.1", `{"items": []}`)
	checks := openspec.Diagnose(p, false)
	if len(checks) != 1 || checks[0].Status != doctor.NotReady || checks[0].NextAction != "`orai setup`" {
		t.Fatalf("%+v", checks)
	}
}

// OpenSpec 1.x wrote commands and an AGENTS.md block; setup must not run it.
func TestOldOpenSpecIsUnsupportedAndNotRun(t *testing.T) {
	p := writeProject(t, declared)
	log := fakeOpenSpec(t, "1.13.2", `{"items": []}`)
	if checks := openspec.Diagnose(p, false); checks[0].Status != doctor.Unsupported {
		t.Fatalf("%+v", checks)
	}
	if line := openspec.SetupStep(p); !strings.HasPrefix(line, "openspec: skipped") {
		t.Fatal(line)
	}
	if strings.Contains(calls(t, log), "init") {
		t.Fatal("init ran on OpenSpec 1.x")
	}
}

func TestDeepValidationNamesFailingSpecs(t *testing.T) {
	p := writeProject(t, declared)
	fakeOpenSpec(t, "2.1.1", `{"items": [{"id": "auth", "valid": false}, {"id": "billing", "valid": true}]}`)
	openspec.SetupStep(p)
	checks := openspec.Diagnose(p, true)
	if len(checks) != 2 || checks[1].Component != "openspec.specs" || checks[1].Status != doctor.Degraded ||
		!strings.Contains(checks[1].Reason, "1 of 2") || !strings.Contains(checks[1].Reason, "auth") {
		t.Fatalf("%+v", checks)
	}
}

func TestDeepValidationOfValidSpecsIsHealthy(t *testing.T) {
	p := writeProject(t, declared)
	fakeOpenSpec(t, "2.1.1", `{"items": [{"id": "auth", "valid": true}]}`)
	openspec.SetupStep(p)
	if checks := openspec.Diagnose(p, true); checks[1].Status != doctor.Healthy {
		t.Fatalf("%+v", checks)
	}
}

func TestUnreadableValidationOutputIsNotHealthy(t *testing.T) {
	p := writeProject(t, declared)
	fakeOpenSpec(t, "2.1.1", "not json")
	openspec.SetupStep(p)
	if checks := openspec.Diagnose(p, true); checks[1].Status != doctor.Blocked {
		t.Fatalf("%+v", checks)
	}
}

// 시나리오: 이미 설치된 OpenSpec 스킬
func TestSetupLeavesInstalledOpenSpecSkillsAlone(t *testing.T) {
	p := writeProject(t, declared)
	log := fakeOpenSpec(t, "2.1.1", `{"items": []}`)
	skill := filepath.Join(p.Root, ".agents/skills/openspec-propose/SKILL.md")
	if err := os.MkdirAll(filepath.Dir(skill), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(skill, []byte("the user's"), 0o644); err != nil {
		t.Fatal(err)
	}
	openspec.SetupStep(p)
	if !strings.Contains(calls(t, log), "init --tools claude,codex --scope global") {
		t.Fatalf("an installed skill was taken for a set up project:\n%s", calls(t, log))
	}
	if data, _ := os.ReadFile(skill); string(data) != "the user's" {
		t.Fatalf("the skill changed: %q", data)
	}
}

// 시나리오: 이 컴퓨터에 OpenSpec 스킬이 없다
// A project set up by an older Orai (init --tools none) or on another computer has
// openspec/changes but no skills here: doctor says so and setup installs them.
func TestSetupInstallsMissingSkillsInASetUpProject(t *testing.T) {
	p := writeProject(t, declared)
	log := fakeOpenSpec(t, "2.4.1", `{"items": []}`)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	checks := openspec.Diagnose(p, false)
	if len(checks) != 1 || checks[0].Status != doctor.Degraded || !strings.Contains(checks[0].Reason, "skills") || !strings.Contains(checks[0].NextAction, "orai setup") {
		t.Fatalf("%+v", checks)
	}
	if line := openspec.SetupStep(p); !strings.Contains(line, "installed its skills") {
		t.Fatal(line)
	}
	if !strings.Contains(calls(t, log), "init --tools claude,codex --scope global") {
		t.Fatalf("calls:\n%s", calls(t, log))
	}
	if checks := openspec.Diagnose(p, false); checks[0].Status != doctor.Healthy {
		t.Fatalf("%+v", checks)
	}
}

// fakeList puts an `openspec` first on PATH whose `list --json` prints listing, or
// fails with listing on stderr when fail is set.
func fakeList(t *testing.T, listing string, fail bool) {
	t.Helper()
	bin := t.TempDir()
	body := "cat <<'JSON'\n" + listing + "\nJSON\n"
	if fail {
		body = "echo '" + listing + "' >&2\nexit 1\n"
	}
	script := "#!/bin/sh\nif [ \"$1\" = list ]; then\n" + body + "fi\n"
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// Scenario: 병합 전 진행 — every active change with OpenSpec's counts, finished ones marked.
func TestProgressListsChangesInProgress(t *testing.T) {
	p := writeProject(t, declared)
	if _, ok, err := openspec.Progress(p.Config.OpenSpec, p.Root); ok || err != nil {
		t.Fatalf("no openspec folder: ok %v err %v", ok, err)
	}
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeList(t, `{"changes":[{"name":"add-x","completedTasks":2,"totalTasks":5,"status":"in-progress"},
{"name":"done-y","completedTasks":3,"totalTasks":3,"status":"complete"}]}`, false)
	changes, ok, err := openspec.Progress(p.Config.OpenSpec, p.Root)
	if !ok || err != nil || len(changes) != 2 || changes[0] != (openspec.Change{Name: "add-x", Completed: 2, Total: 5}) ||
		changes[1] != (openspec.Change{Name: "done-y", Completed: 3, Total: 3, Complete: true}) {
		t.Fatalf("changes %+v ok %v err %v", changes, ok, err)
	}
	if _, ok, _ := openspec.Progress(nil, p.Root); ok {
		t.Fatal("not declared must report nothing")
	}
}

// Scenario: OpenSpec 실패 — a failure is an error, not an empty list.
func TestProgressReportsAFailure(t *testing.T) {
	p := writeProject(t, declared)
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec"), 0o755); err != nil {
		t.Fatal(err)
	}
	fakeList(t, "broken config", true)
	changes, ok, err := openspec.Progress(p.Config.OpenSpec, p.Root)
	if !ok || err == nil || !strings.Contains(err.Error(), "broken config") || changes != nil {
		t.Fatalf("changes %v ok %v err %v", changes, ok, err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, ok, err := openspec.Progress(p.Config.OpenSpec, p.Root); !ok || err == nil {
		t.Fatalf("missing binary: ok %v err %v", ok, err)
	}
}
