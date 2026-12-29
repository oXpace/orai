package openspec_test

import (
	"os"
	"path/filepath"
	"strconv"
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

// writeFile writes text under the project, making its folders.
func writeFile(t *testing.T, p *project.Project, rel, text string) string {
	t.Helper()
	path := filepath.Join(p.Root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// 시나리오: 프로젝트에 설치된 OpenSpec 스킬 / 프로젝트에 스킬을 두기로 한 설정 / 스킬은 있고 change 폴더가 없다
// A global init deletes the project's own OpenSpec skills (every tool's) and its
// skillsScope, so setup never runs one there. The doctor's next step has to be one
// that changes what it reports.
func TestAProjectKeepingItsOwnSkillsGetsNoGlobalInit(t *testing.T) {
	const projectInit = "openspec init --tools claude,codex --scope project"
	for name, c := range map[string]struct {
		files   map[string]string
		changes bool
		global  bool // the skills are on this computer too
		init    string
		status  string
		next    string
	}{
		"codex skills":              {files: map[string]string{".agents/skills/openspec-propose/SKILL.md": "the user's"}, changes: true, status: doctor.Healthy},
		"claude skills":             {files: map[string]string{".claude/skills/openspec/SKILL.md": "the user's"}, changes: true, status: doctor.Healthy},
		"skills, no changes":        {files: map[string]string{".agents/skills/openspec/SKILL.md": "the user's"}, init: "init --tools none", status: doctor.Healthy},
		"also global, no changes":   {files: map[string]string{".agents/skills/openspec/SKILL.md": "the user's"}, global: true, init: "init --tools none", status: doctor.Healthy},
		"another tool's skills":     {files: map[string]string{".cursor/skills/openspec/SKILL.md": "the user's"}, changes: true, status: doctor.Degraded, next: projectInit},
		"project scope":             {files: map[string]string{"openspec/config.yaml": "schema: spec-driven\nskillsScope: \"project\" # team\n"}, changes: true, status: doctor.Degraded, next: projectInit},
		"project scope, yml":        {files: map[string]string{"openspec/config.yml": "skillsScope: project\n"}, changes: true, status: doctor.Degraded, next: projectInit},
		"project scope, global":     {files: map[string]string{"openspec/config.yaml": "skillsScope: project\n"}, changes: true, global: true, status: doctor.Healthy},
		"project scope, no changes": {files: map[string]string{"openspec/config.yaml": "skillsScope: project\n"}, init: "init --tools none", status: doctor.Degraded, next: projectInit},
	} {
		t.Run(name, func(t *testing.T) {
			p := writeProject(t, declared)
			log := fakeOpenSpec(t, "2.5.0", `{"items": []}`)
			for rel, text := range c.files {
				writeFile(t, p, rel, text)
			}
			if c.changes {
				writeFile(t, p, "openspec/changes/.gitkeep", "")
			}
			if c.global {
				home, _ := os.UserHomeDir()
				for _, rel := range openspec.SkillDirs {
					os.MkdirAll(filepath.Join(home, filepath.FromSlash(rel)), 0o755)
				}
			}
			for i := 0; i < 2; i++ {
				if line := openspec.SetupStep(p); strings.Contains(line, "failed") || (c.next != "") != strings.Contains(line, projectInit) {
					t.Fatal(line)
				}
			}
			got := calls(t, log)
			if strings.Contains(got, "--scope global") {
				t.Fatalf("a global init ran:\n%s", got)
			}
			if want := min(1, len(c.init)); strings.Count(got, "init ") != want || !strings.Contains(got, c.init) {
				t.Fatalf("want %q once:\n%s", c.init, got)
			}
			for rel, text := range c.files {
				if data, _ := os.ReadFile(filepath.Join(p.Root, rel)); string(data) != text {
					t.Errorf("%s changed: %q", rel, data)
				}
			}
			check := openspec.Diagnose(p, false)[0]
			if check.Status != c.status || !strings.Contains(check.NextAction, c.next) || strings.Contains(check.NextAction, "orai setup") {
				t.Fatalf("%+v", check)
			}
		})
	}
}

// A project path is not a pattern: skills under one with glob characters still count.
func TestSkillsAreFoundUnderAnyProjectPath(t *testing.T) {
	p := writeProject(t, declared)
	log := fakeOpenSpec(t, "2.5.0", `{"items": []}`)
	moved := *p
	moved.Root = filepath.Join(p.Root, "a[b]*")
	writeFile(t, &moved, "openspec/changes/.gitkeep", "")
	writeFile(t, &moved, ".agents/skills/openspec/SKILL.md", "the user's")
	if line := openspec.SetupStep(&moved); strings.Contains(calls(t, log), "init") {
		t.Fatalf("init ran: %s\n%s", line, calls(t, log))
	}
}

// skillsScope in a comment, nested or global is not the project's choice.
func TestOnlyATopLevelProjectScopeKeepsSkillsInTheProject(t *testing.T) {
	for _, text := range []string{"# skillsScope: project\n", "context: |\n  skillsScope: project\n", "skillsScope: global\n"} {
		p := writeProject(t, declared)
		log := fakeOpenSpec(t, "2.5.0", `{"items": []}`)
		writeFile(t, p, "openspec/config.yaml", text)
		openspec.SetupStep(p)
		if !strings.Contains(calls(t, log), "--scope global") {
			t.Errorf("%q kept setup from installing the skills", text)
		}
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

// fakeSchema answers `openspec schema which <name> --json` and `schema validate --json`
// with the outputs and exit codes OpenSpec 2.4.2 and 2.5.0 print.
func fakeSchema(t *testing.T, which, validate string, code int) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\ncase \"$1 $2\" in\n--version*) echo 2.5.0 ;;\n" +
		"validate*) echo '{\"items\": []}' ;;\n" +
		"'schema which') cat <<'JSON'\n" + which + "\nJSON\nexit " + strconv.Itoa(code) + " ;;\n" +
		"'schema validate') cat <<'JSON'\n" + validate + "\nJSON\nexit " + strconv.Itoa(code) + " ;;\nesac\n"
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("HOME", t.TempDir())
}

// 시나리오: 없는 스키마 / 읽지 못하는 schema 명령 / 프로젝트 스키마 검증
func TestSchemaDiagnosis(t *testing.T) {
	const missing = `{"error": "Schema 'nope' not found", "available": ["spec-driven", "team"]}`
	const found = `{"name": "team", "source": "project"}`
	const valid = `{"valid": true, "schemas": [{"name": "team", "valid": true, "issues": []}]}`
	const invalid = `{"valid": false, "schemas": [{"name": "team", "valid": false, "issues": [{"message": "Parse error"}]}, {"name": "ok", "valid": true}]}`
	for name, c := range map[string]struct {
		config, which, validate string
		code                    int
		schemas, deep           bool
		status                  string // "" for no openspec.schema check
		say                     string
	}{
		"built in":              {config: "schema: spec-driven\n", which: missing, code: 1},
		"no schema line":        {config: "context: |\n  schema: nope\n", which: missing, code: 1},
		"missing":               {config: "schema: \"nope\" # ours\n", which: missing, code: 1, status: doctor.Degraded, say: "spec-driven, team"},
		"found":                 {config: "schema: team\n", which: found},
		"command unreadable":    {config: "schema: team\n", which: "error: unknown command 'schema'", code: 1, status: doctor.NotChecked},
		"deep, valid":           {config: "schema: team\n", which: found, validate: valid, schemas: true, deep: true, status: doctor.Healthy, say: "1"},
		"deep, invalid":         {config: "schema: spec-driven\n", validate: invalid, code: 1, schemas: true, deep: true, status: doctor.Degraded, say: "team: Parse error"},
		"deep, unreadable":      {config: "schema: spec-driven\n", validate: "?", code: 1, schemas: true, deep: true, status: doctor.NotChecked},
		"deep, none of its own": {config: "schema: spec-driven\n", validate: "?", code: 1, deep: true},
		"schemas, not deep":     {config: "schema: spec-driven\n", validate: invalid, code: 1, schemas: true},
	} {
		t.Run(name, func(t *testing.T) {
			p := writeProject(t, declared)
			fakeSchema(t, c.which, c.validate, c.code)
			writeFile(t, p, "openspec/changes/.gitkeep", "")
			writeFile(t, p, ".agents/skills/openspec/SKILL.md", "x")
			writeFile(t, p, "openspec/config.yaml", c.config)
			if c.schemas {
				writeFile(t, p, "openspec/schemas/team/schema.yaml", "name: team\n")
			}
			checks := openspec.Diagnose(p, c.deep)
			if checks[0].Status != doctor.Healthy || checks[1].Component != "openspec.specs" {
				t.Fatalf("%+v", checks)
			}
			var got []doctor.Check
			for _, check := range checks[2:] {
				if check.Component == "openspec.schema" {
					got = append(got, check)
				}
			}
			if c.status == "" {
				if len(got) != 0 {
					t.Fatalf("%+v", got)
				}
				return
			}
			if len(got) != 1 || got[0].Status != c.status || !strings.Contains(got[0].Reason+got[0].NextAction, c.say) {
				t.Fatalf("%+v", got)
			}
		})
	}
}

// The schema problem shows even while the skills are missing.
func TestAMissingSchemaIsNotHiddenByMissingSkills(t *testing.T) {
	p := writeProject(t, declared)
	fakeSchema(t, `{"error": "Schema 'nope' not found", "available": ["spec-driven"]}`, "", 1)
	writeFile(t, p, "openspec/changes/.gitkeep", "")
	writeFile(t, p, "openspec/config.yaml", "schema: nope\n")
	checks := openspec.Diagnose(p, false)
	if len(checks) != 2 || checks[0].Status != doctor.Degraded || checks[1].Component != "openspec.schema" {
		t.Fatalf("%+v", checks)
	}
}

// An empty `presets:` links nothing, and OpenSpec 2.4.2 and 2.5.0 then list no presets.
func TestLinksPresets(t *testing.T) {
	for config, want := range map[string]bool{
		"schema: spec-driven\n": false,
		"presets:\n":            false,
		"presets: []\n":         false,
		"presets: [ ]\n":        false,
		"presets:\n# none yet\nrules:\n  tasks:\n    - presets:\n":    false,
		"  presets:\n    - path: x\n":                                 false,
		"presets:\n  - path: ../coll\n    use: [team]\n":              true,
		"schema: a\npresets: # ours\n\n  # local\n- path: ../coll\n":  true,
		"presets: [{path: ../coll, use: [team]}]\n":                   true,
		"presets: [\n  {path: ../coll, use: [team]}\n]\ncontext: a\n": true,
	} {
		p := writeProject(t, "schema = 2\nsession = \"t\"\n")
		writeFile(t, p, "openspec/config.yaml", config)
		if got := openspec.LinksPresets(p.Root); got != want {
			t.Errorf("%q: %v, want %v", config, got, want)
		}
	}
}
