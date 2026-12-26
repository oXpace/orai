package migrate

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/setup"
)

// Contract tests for add-setup-migrations (openspec setup-migrations). The home folder
// is a temporary one: the guided setup also looks for other tools' guidance there.

func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "orai-migrate-home-")
	if err != nil {
		panic(err)
	}
	scaffold.Home = func() (string, error) { return home, nil }
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

const builtinToml = "schema = 2\nsession = \"orai\"\n\n[integrations.shelf]\nengine = \"builtin\"\ncollections = { docs = \"docs\" }\n"

func newProject(t *testing.T, toml string) string {
	t.Helper()
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, project.ConfigName), toml)
	write(t, filepath.Join(root, "docs", "a.md"), "# a\n")
	return root
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func ids(found []setup.Leftover) map[string]setup.Leftover {
	out := map[string]setup.Leftover{}
	for _, l := range found {
		out[l.ID] = l
	}
	return out
}

func apply(t *testing.T, root string, l setup.Leftover) *backup.Run {
	t.Helper()
	run := backup.New(root, "test")
	if err := l.Apply(run); err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
	return run
}

// Scenario: schema 1 프로젝트 / 정리한 뒤 다시 실행
func TestSchemaOneIsConvertedLineByLine(t *testing.T) {
	old := "# mine\nschema = 1   # old\nsession = \"orai\"\n\n[integrations.wiki]\ncollections = { docs = \"docs\" }\n"
	root := newProject(t, old)
	found := ids(Find(root))
	l, ok := found["config-schema-1"]
	if !ok || !l.Early || l.Owner != "project" || len(found) != 1 {
		t.Fatalf("found %+v", found)
	}
	apply(t, root, l)
	data, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	want := "# mine\nschema = 2   # old\nsession = \"orai\"\n\n[integrations.shelf]\ncollections = { docs = \"docs\" }\n"
	if string(data) != want {
		t.Fatalf("orai.toml:\n%s", data)
	}
	if _, err := project.Load(root); err != nil {
		t.Fatal(err)
	}
	if _, again := ids(Find(root))["config-schema-1"]; again {
		t.Fatal("found again after applying")
	}
}

// Scenario: 남은 shelf 등록 / shelf 등록을 정리한다 / 다른 컴퓨터에서 받은 checkout
func TestALeftoverShelfRegistrationIsOwnedByItsCheck(t *testing.T) {
	root := newProject(t, builtinToml) // no .orai: a fresh checkout
	codex := "[mcp_servers.other]\ncommand = \"x\"\n\n[mcp_servers.shelf]\nurl = \"http://127.0.0.1:1/mcp\"\n"
	write(t, filepath.Join(root, ".codex", "config.toml"), codex)
	found := Find(root)
	l, ok := ids(found)["shelf-registration-left"]
	if !ok || l.Owner != "shelf.registration" {
		t.Fatalf("found %+v", found)
	}
	checks := Annotate([]doctor.Check{doctor.New("shelf.registration", doctor.Degraded, "x", "Remove that entry")}, found)
	if !strings.Contains(checks[0].NextAction, "`orai setup` settles it") {
		t.Fatalf("owner check %+v", checks[0])
	}
	if c := Check(found); c.Status != doctor.Healthy {
		t.Fatalf("reported twice: %+v", c)
	}
	apply(t, root, l)
	data, _ := os.ReadFile(filepath.Join(root, ".codex", "config.toml"))
	if string(data) != "[mcp_servers.other]\ncommand = \"x\"\n\n" {
		t.Fatalf("config.toml:\n%q", data)
	}
	if _, again := ids(Find(root))["shelf-registration-left"]; again {
		t.Fatal("found again")
	}
}

// A role named with a word a later version reserves is reported with its version.
func TestARoleNamedAReservedWordIsALeftover(t *testing.T) {
	for name, since := range map[string]string{"trace": "0.11.0", "board": "0.16.0"} {
		root := newProject(t, builtinToml+"\n[roles."+name+"]\nprovider = \"codex\"\n")
		l, ok := ids(Find(root))["role-name-reserved"]
		if !ok || l.Owner != "project" || !strings.Contains(l.Since, since) || !strings.Contains(l.Summary, name) {
			t.Fatalf("%s: found %+v", name, l)
		}
	}
}

// Scenario: 다른 검사가 없는 흔적 — copied codegraph PID files.
func TestCopiedCodegraphPIDsAreReportedAndMoved(t *testing.T) {
	root := newProject(t, builtinToml+"\n[roles.dev]\nprovider = \"claude\"\nworktree = \".worktrees/dev\"\n")
	write(t, filepath.Join(root, ".codegraph", "writer.pid"), "4242\n")
	copied := filepath.Join(root, ".worktrees", "dev", ".codegraph", "writer.pid")
	write(t, copied, "4242\n")
	found := Find(root)
	c := Check(found)
	leftovers, _ := c.Detail["leftovers"].([]map[string]any)
	if c.Status != doctor.Degraded || len(leftovers) != 1 || leftovers[0]["id"] != "codegraph-pid-copied" || leftovers[0]["applies"] != true {
		t.Fatalf("check %+v", c)
	}
	run := apply(t, root, ids(found)["codegraph-pid-copied"])
	if _, err := os.Stat(copied); !os.IsNotExist(err) {
		t.Fatal("still there")
	}
	if _, err := os.Stat(filepath.Join(root, ".codegraph", "writer.pid")); err != nil {
		t.Fatal("the project folder's own file moved")
	}
	if _, err := os.Stat(filepath.Join(run.Folder, ".worktrees", "dev", ".codegraph", "writer.pid")); err != nil {
		t.Fatal("not in the backup")
	}
}

// Scenario: 남은 색인 / 엔진을 정하지 않은 색인
func TestQMDIndexLeftovers(t *testing.T) {
	root := newProject(t, builtinToml)
	write(t, filepath.Join(root, ".orai", "shelf", "index.sqlite"), "db")
	run := apply(t, root, ids(Find(root))["shelf-index-left"])
	if _, err := os.Stat(filepath.Join(root, ".orai", "shelf")); !os.IsNotExist(err) {
		t.Fatal("index still there")
	}
	if _, err := os.Stat(filepath.Join(run.Folder, ".orai", "shelf", "index.sqlite")); err != nil {
		t.Fatal("index not in the backup")
	}

	unset := newProject(t, strings.Replace(builtinToml, "engine = \"builtin\"\n", "", 1))
	write(t, filepath.Join(unset, ".orai", "shelf", "index.sqlite"), "db")
	l, ok := ids(Find(unset))["shelf-engine-unset"]
	if !ok || l.Choose == nil || l.Owner != "shelf.engine" {
		t.Fatalf("engine unset: %+v", l)
	}
	var out bytes.Buffer
	g := &setup.Guide{In: bufio.NewReader(strings.NewReader("2\n\n")), Out: &out}
	picked, err := l.Choose(g)
	if err != nil {
		t.Fatal(err)
	}
	apply(t, unset, picked)
	local, _ := os.ReadFile(filepath.Join(unset, "orai.local.toml"))
	if !strings.Contains(string(local), "engine = \"builtin\"") {
		t.Fatalf("orai.local.toml:\n%s", local)
	}
}

// Scenario: 에이전트가 부른 setup / 기본은 적용하지 않는다 / 대화형 setup이 하나씩 묻고 적용한다
func TestOnlyTheGuidedSetupAppliesLeftovers(t *testing.T) {
	setup.Leftovers = Find
	t.Cleanup(func() { setup.Leftovers = nil })
	root := newProject(t, builtinToml)
	codex := "[mcp_servers.shelf]\nurl = \"http://127.0.0.1:1/mcp\"\n"
	path := filepath.Join(root, ".codex", "config.toml")
	write(t, path, codex)
	none := func(*project.Project) []doctor.Check { return nil }

	var out bytes.Buffer
	if _, err := setup.Run(root, scaffold.Options{}, true, false, &out, nil, none); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != codex || !strings.Contains(out.String(), "shelf-registration-left") {
		t.Fatalf("dry run: %q\n%s", data, out.String())
	}

	guide := func(input string) (*setup.Guide, *bytes.Buffer) {
		var b bytes.Buffer
		return &setup.Guide{In: bufio.NewReader(strings.NewReader(input)), Out: &b, Version: "dev",
			LookPath: func(string) (string, error) { return "", os.ErrNotExist }, Migrations: Find,
			UsesQMD: func(*project.Project) bool { return false }}, &b
	}
	g, b := guide(strings.Repeat("\n", 20))
	g.Auto = true
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, none); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != "" {
		t.Fatalf("the non-interactive setup did not apply it: %q\n%s", data, b.String())
	}
	write(t, path, codex)
	// roles, engine, the OpenSpec and code graph tables: Enter; the leftover: apply
	// (the default); summary: proceed.
	g, b = guide("\n\n\n\n\n\n")
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, none); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	if data, _ := os.ReadFile(path); string(data) != "" {
		t.Fatalf("not applied:\n%s\n%s", data, b.String())
	}
}

// Scenario: schema 1 프로젝트 (대화형 setup이 설정을 읽기 전에 묻고, 나머지 setup이 이어진다)
func TestTheGuidedSetupConvertsSchemaOneFirst(t *testing.T) {
	root := newProject(t, "schema = 1\nsession = \"orai\"\n\n[integrations.wiki]\ncollections = { docs = \"docs\" }\n")
	var b bytes.Buffer
	g := &setup.Guide{In: bufio.NewReader(strings.NewReader("2\n\n\n")), Out: &b, Version: "dev",
		LookPath: func(string) (string, error) { return "", os.ErrNotExist }, Migrations: Find,
		UsesQMD: func(*project.Project) bool { return false }}
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, func(*project.Project) []doctor.Check { return nil }); err != nil {
		t.Fatalf("%v\n%s", err, b.String())
	}
	data, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	if !strings.HasPrefix(string(data), "schema = 2\n") || !strings.Contains(string(data), "[integrations.shelf]") {
		t.Fatalf("orai.toml:\n%s", data)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatalf("the rest of setup did not run:\n%s", b.String())
	}
}
