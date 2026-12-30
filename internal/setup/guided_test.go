package setup_test

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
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

// Contract tests for add-guided-setup (openspec guided-setup). Nothing here may reach
// the real home folder: TestMain points it at a temporary one.

func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "orai-setup-home-")
	if err != nil {
		panic(err)
	}
	scaffold.Home = func() (string, error) { return home, nil }
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

// fakeHome gives a test its own home folder.
func fakeHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	old := scaffold.Home
	scaffold.Home = func() (string, error) { return home, nil }
	t.Cleanup(func() { scaffold.Home = old })
	return home
}

type harness struct {
	out     bytes.Buffer
	mise    []string
	stopped int
	qmd     bool
}

func (h *harness) guide(input string) *setup.Guide {
	return &setup.Guide{In: bufio.NewReader(strings.NewReader(input)), Out: &h.out, Version: "9.9.9",
		LookPath: func(string) (string, error) { return "/usr/bin/mise", nil },
		MiseUse: func(root, spec string) error {
			h.mise = append(h.mise, spec)
			return os.WriteFile(filepath.Join(root, "mise.toml"), []byte("[tools]\n\"github:oXpace/orai\" = \"latest\"\n"), 0o644)
		},
		UsesQMD:   func(*project.Project) bool { return h.qmd },
		StopShelf: func(*project.Project) error { h.stopped++; return nil }}
}

func noDiagnosis(*project.Project) []doctor.Check { return nil }

// newProject makes a project the way a plain setup does, then strips the tables named.
func newProject(t *testing.T, strip ...string) string {
	t.Helper()
	root := resolvePath(t, t.TempDir())
	if _, err := setup.Run(root, scaffold.Options{}, false, false, &bytes.Buffer{}, nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, project.ConfigName)
	data, _ := os.ReadFile(path)
	text := string(data)
	for _, table := range strip {
		text, _ = setup.RemoveTOMLTable(text, table)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(root, ".orai", "backups")); err != nil {
		t.Fatal(err)
	}
	return root
}

// snapshot lists every file under root (outside .orai/backups) with its content.
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() && (rel == ".git" || rel == filepath.Join(".orai", "backups")) {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			data, _ := os.ReadFile(path)
			files[rel] = string(data)
		}
		return nil
	})
	return files
}

func sameFiles(t *testing.T, a, b map[string]string, skip ...string) {
	t.Helper()
	ignored := map[string]bool{}
	for _, s := range skip {
		ignored[s] = true
	}
	for path, text := range a {
		if !ignored[path] && b[path] != text {
			t.Errorf("%s differs", path)
		}
	}
	for path := range b {
		if _, ok := a[path]; !ok && !ignored[path] {
			t.Errorf("%s only in the second", path)
		}
	}
}

func backupRuns(t *testing.T, root string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Join(root, ".orai", "backups"))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

// Scenario: Enter만 누른다
func TestEnterThroughoutGivesWhatTheNonInteractiveSetupGives(t *testing.T) {
	fakeHome(t)
	guided, plain := newProject(t, "integrations.openspec"), newProject(t, "integrations.openspec")
	h := &harness{}
	if _, err := setup.RunGuided(guided, scaffold.Options{}, false, h.guide(strings.Repeat("\n", 20)), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	auto := &harness{}
	g := auto.guide("")
	g.Auto = true
	if _, err := setup.RunGuided(plain, scaffold.Options{}, false, g, nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	sameFiles(t, snapshot(t, guided), snapshot(t, plain), filepath.Join(".orai", "project.json"), filepath.Join(".orai", "backups"))
	if len(h.mise) != 1 || len(auto.mise) != 1 || h.stopped != 0 || strings.Contains(auto.out.String(), "Go ahead?") {
		t.Fatalf("Enter and the non-interactive setup differ: %+v %+v", h, auto)
	}
	for _, q := range []string{"Add it (latest)", "Add some?", "Change the engine?", "[integrations.openspec]", "Go ahead?"} {
		if !strings.Contains(h.out.String(), q) {
			t.Errorf("not asked: %s", q)
		}
	}
}

// Scenario: 요약에서 취소 / 질문 중 입력이 끝난다 / 잘못된 답
func TestNothingChangesBeforeProceed(t *testing.T) {
	fakeHome(t)
	root := newProject(t)
	before := snapshot(t, root)
	h := &harness{}
	// pin: 2, roles: 2 (preset), engine: Enter, then cancel at the summary.
	_, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide("7\n2\n2\n\n3\n"), nil, noDiagnosis)
	if !errors.Is(err, setup.ErrCancelled) || !strings.Contains(h.out.String(), "Answer with a number from 1 to 2") {
		t.Fatalf("cancel: %v\n%s", err, h.out.String())
	}
	sameFiles(t, before, snapshot(t, root))
	if len(h.mise) != 0 || len(backupRuns(t, root)) != 0 {
		t.Fatalf("something ran: %+v %v", h.mise, backupRuns(t, root))
	}
	h = &harness{}
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide("\n"), nil, noDiagnosis); !errors.Is(err, setup.ErrCancelled) {
		t.Fatalf("EOF at the second question: %v", err)
	}
	sameFiles(t, before, snapshot(t, root))
}

// Scenario: 역할을 옵션으로 준다 / 고정이 없다
func TestGivenRolesAreNotAskedAndAPinRunsMiseOnce(t *testing.T) {
	fakeHome(t)
	root := newProject(t)
	role, _ := scaffold.ParseRole("dev=claude")
	h := &harness{}
	if _, err := setup.RunGuided(root, scaffold.Options{Roles: []scaffold.RoleSpec{role}}, false, h.guide("2\n\n\n"), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h.out.String(), "Add some?") || !strings.Contains(h.out.String(), "dev") {
		t.Fatalf("roles asked or missing:\n%s", h.out.String())
	}
	if len(h.mise) != 1 || h.mise[0] != scaffold.InstallSpec {
		t.Fatalf("mise %v", h.mise)
	}
	if !strings.Contains(h.out.String(), "orai setup --restore") {
		t.Fatalf("no restore hint:\n%s", h.out.String())
	}
}

// Scenario: QMD에서 내장 검색으로
func TestSwitchingToTheBuiltInSearchForThisComputer(t *testing.T) {
	fakeHome(t)
	root := newProject(t)
	shared, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	if err := os.MkdirAll(filepath.Join(root, ".orai", "shelf"), 0o700); err != nil {
		t.Fatal(err)
	}
	h := &harness{qmd: true}
	// pin: no, roles: none, engine: switch, file: this computer, then proceed.
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide("\n\n2\n\n\n"), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	local, _ := os.ReadFile(filepath.Join(root, "orai.local.toml"))
	if !strings.Contains(string(local), "[integrations.shelf]\nengine = \"builtin\"") {
		t.Fatalf("orai.local.toml:\n%s", local)
	}
	if after, _ := os.ReadFile(filepath.Join(root, project.ConfigName)); string(after) != string(shared) || h.stopped != 1 {
		t.Fatalf("orai.toml changed or server not stopped (%d)", h.stopped)
	}
	if _, err := os.Stat(filepath.Join(root, ".orai", "shelf")); err != nil {
		t.Fatal("the index was removed")
	}
}

// Scenario: 표가 없는 기존 프로젝트
func TestAddingTheOpenSpecTableKeepsEveryLineAbove(t *testing.T) {
	fakeHome(t)
	root := newProject(t, "integrations.openspec")
	before, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	h := &harness{}
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide("\n\n\n2\n\n"), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	if !strings.HasPrefix(string(after), string(before)) || !strings.HasSuffix(string(after), "\n[integrations.openspec]\n") {
		t.Fatalf("orai.toml:\n%s", after)
	}
	runs := backupRuns(t, root)
	if len(runs) != 1 {
		t.Fatalf("runs %v", runs)
	}
	if kept, _ := os.ReadFile(filepath.Join(root, ".orai", "backups", runs[0], project.ConfigName)); string(kept) != string(before) {
		t.Fatal("original orai.toml not kept")
	}
}

// Scenario: 프로젝트의 OpenSpec 스킬 / 사용자 폴더의 CodeGraph 블록 / 다른 폴더를 가리키는 스킬 링크 / 기본은 남긴다
func TestOverlapsAreRemovedOneByOneWithABackup(t *testing.T) {
	home := fakeHome(t)
	root := newProject(t)
	skill := filepath.Join(root, ".claude", "skills", "amq-cli")
	if err := os.MkdirAll(skill, 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(skill, "SKILL.md"), []byte("propose\n"), 0o644)
	claude := filepath.Join(home, ".claude", "CLAUDE.md")
	os.MkdirAll(filepath.Dir(claude), 0o755)
	mine := "my own rule\n<!-- CODEGRAPH_START -->\nuse codegraph\n<!-- CODEGRAPH_END -->\nanother rule\n"
	os.WriteFile(claude, []byte(mine), 0o644)
	target := filepath.Join(home, ".agents", "skills", "amq-coop")
	os.MkdirAll(target, 0o755)
	os.WriteFile(filepath.Join(target, "SKILL.md"), []byte("s\n"), 0o644)
	link := filepath.Join(home, ".claude", "skills", "amq-coop")
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	// Enter for every question: the project's item goes (the default), nothing in the
	// user's folders changes.
	h := &harness{}
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide(strings.Repeat("\n", 20)), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(claude); string(data) != mine {
		t.Fatal("a default changed CLAUDE.md")
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatal("a default moved the link")
	}

	// Order: roles, engine; user items: CLAUDE.md block, then skills:
	// ~/.claude/skills/amq-coop (remove), ~/.agents/skills/amq-coop (keep).
	h = &harness{}
	out := h.guide("\n\n2\n2\n\n\n")
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, out, nil, noDiagnosis); err != nil {
		t.Fatalf("%v\n%s", err, h.out.String())
	}
	if !strings.Contains(h.out.String(), "affects every project") {
		t.Fatal("the user-folder warning is missing")
	}
	if _, err := os.Stat(skill); !os.IsNotExist(err) {
		t.Fatal("project skill still in place")
	}
	if data, _ := os.ReadFile(claude); string(data) != "my own rule\nanother rule\n" {
		t.Fatalf("CLAUDE.md:\n%s", data)
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatal("link still in place")
	}
	if data, err := os.ReadFile(filepath.Join(target, "SKILL.md")); err != nil || string(data) != "s\n" {
		t.Fatal("the link's target was touched")
	}
	found := false
	for _, r := range backupRuns(t, root) {
		_, err := os.Stat(filepath.Join(root, ".orai", "backups", r, ".claude", "skills", "amq-cli", "SKILL.md"))
		found = found || err == nil
	}
	if !found {
		t.Fatal("skill not in a backup")
	}
}

// The preset and hand-named roles reach orai.toml; an engine written to orai.toml rides
// together with a new table in one edit.
func TestRolesAndASharedEngineChangeAreApplied(t *testing.T) {
	fakeHome(t)
	root := newProject(t)
	h := &harness{}
	// pin: no, roles: preset, engine: Enter, then proceed.
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, h.guide("\n2\n\n\n"), nil, noDiagnosis); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, project.ConfigName))
	if !strings.Contains(string(data), "[roles.manager]") || !strings.Contains(string(data), "[roles.engineer]") {
		t.Fatalf("preset roles missing:\n%s", data)
	}

	named := newProject(t, "integrations.codegraph")
	h = &harness{}
	// pin: no, roles: by hand (one bad line, one good), engine: switch to QMD in orai.toml,
	// codegraph: add, proceed.
	input := "\n3\nbad line\nlead=codex\n\n2\n2\n2\n\n"
	if _, err := setup.RunGuided(named, scaffold.Options{}, false, h.guide(input), nil, noDiagnosis); err != nil {
		t.Fatalf("%v\n%s", err, h.out.String())
	}
	data, _ = os.ReadFile(filepath.Join(named, project.ConfigName))
	text := string(data)
	if !strings.Contains(text, "[roles.lead]") || !strings.Contains(text, "engine = \"qmd\"") || !strings.Contains(text, "\n[integrations.codegraph]\n") {
		t.Fatalf("orai.toml:\n%s\n%s", text, h.out.String())
	}
}

// Scenario: schema 1을 정리하지 않으면 setup은 지금처럼 멈춘다.
func TestDecliningAnEarlyLeftoverStopsSetup(t *testing.T) {
	fakeHome(t)
	root := resolvePath(t, t.TempDir())
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte("schema = 1\n"), 0o644)
	h := &harness{}
	g := h.guide("1\n" + strings.Repeat("\n", 10))
	g.Migrations = func(string) []setup.Leftover {
		return []setup.Leftover{{ID: "config-schema-1", Early: true, Summary: "schema 1", Plan: "convert",
			Apply: func(*backup.Run) error { return nil }}}
	}
	var early setup.ErrEarlyLeftover
	if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, noDiagnosis); !errors.As(err, &early) {
		t.Fatalf("err %v", err)
	}
	if strings.Contains(h.out.String(), "Add some?") {
		t.Fatal("kept asking after the early leftover was declined")
	}
}

// A leftover that fails halfway leaves its files as they were.
func TestAFailedLeftoverIsPutBack(t *testing.T) {
	fakeHome(t)
	root := newProject(t)
	one, two := filepath.Join(root, "one.json"), filepath.Join(root, "two.json")
	os.WriteFile(one, []byte("first\n"), 0o644)
	h := &harness{}
	g := h.guide("\n\n\n2\n\n")
	g.Migrations = func(string) []setup.Leftover {
		return []setup.Leftover{{ID: "broken", Summary: "two files", Plan: "rewrite both",
			Apply: func(run *backup.Run) error {
				kept, _ := run.Save(one)
				os.WriteFile(one, []byte("changed\n"), 0o644)
				run.Changed(one, backup.OpEdit, kept, []byte("changed\n"))
				return os.ErrPermission // the second file fails
			}}}
	}
	code, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, noDiagnosis)
	if err != nil || code != 1 {
		t.Fatalf("code %d err %v", code, err)
	}
	if data, _ := os.ReadFile(one); string(data) != "first\n" {
		t.Fatalf("one.json %q", data)
	}
	if _, err := os.Stat(two); !os.IsNotExist(err) {
		t.Fatal("two.json appeared")
	}
	if !strings.Contains(h.out.String(), "was put back") {
		t.Fatalf("output:\n%s", h.out.String())
	}
}

// meddler is setup's output; it changes the project the first time Go ahead? is asked,
// as another editor or session would.
type meddler struct {
	bytes.Buffer
	do func()
}

func (m *meddler) Write(p []byte) (int, error) {
	if m.do != nil && bytes.Contains(p, []byte("Go ahead?")) {
		do := m.do
		m.do = nil
		do()
	}
	return m.Buffer.Write(p)
}

// Contract tests for fix-setup-and-message-guidance: 질문하는 동안 바뀐 설정은 덮어쓰지 않는다 (#234)
func TestSettingsChangedWhileAskingAreNotOverwritten(t *testing.T) {
	for _, c := range []struct {
		name, file string
		before     string // orai.local.toml before setup, when not ""
		early      bool
		change     func(t *testing.T, path string)
	}{
		{"다른 편집기가 고쳤다", project.ConfigName, "", false, func(t *testing.T, path string) {
			data, _ := os.ReadFile(path)
			os.WriteFile(path, append(data, "\n[docs.owners]\n\"docs/a.md\" = [\"internal/**\"]\n"...), 0o644)
		}},
		{"그사이 지워졌다", project.ConfigName, "", false, func(t *testing.T, path string) { os.Remove(path) }},
		{"그사이 생겼다", "orai.local.toml", "", false, func(t *testing.T, path string) { os.WriteFile(path, nil, 0o644) }},
		{"이 컴퓨터의 설정이 지워졌다", "orai.local.toml", "# mine\n", false, func(t *testing.T, path string) { os.Remove(path) }},
		{"먼저 옮길 옛 형식이 있다", project.ConfigName, "", true, func(t *testing.T, path string) {
			os.WriteFile(path, []byte("schema = 1\n# mine\n"), 0o644)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakeHome(t)
			root := newProject(t, "integrations.openspec")
			path := filepath.Join(root, c.file)
			if c.before != "" {
				os.WriteFile(path, []byte(c.before), 0o644)
			}
			h := &harness{}
			g := h.guide(strings.Repeat("\n", 20))
			if c.early {
				os.WriteFile(path, []byte("schema = 1\n"), 0o644)
				g.Migrations = func(string) []setup.Leftover {
					return []setup.Leftover{{ID: "config-schema-1", Early: true, Summary: "schema 1", Plan: "convert",
						Apply: func(*backup.Run) error { return os.WriteFile(path, []byte("schema = 2\n"), 0o644) }}}
				}
			}
			var changed map[string]string
			g.Out = &meddler{do: func() { c.change(t, path); changed = snapshot(t, root) }}
			_, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, noDiagnosis)
			var stopped setup.ErrChanged
			if !errors.As(err, &stopped) || !strings.Contains(err.Error(), c.file) || !strings.Contains(err.Error(), "`orai setup` again") {
				t.Fatalf("not stopped: %v", err)
			}
			sameFiles(t, changed, snapshot(t, root))
			if len(h.mise) != 0 || len(backupRuns(t, root)) != 0 {
				t.Fatalf("something ran: %v %v", h.mise, backupRuns(t, root))
			}
		})
	}
	t.Run("같은 내용으로 다시 저장했다", func(t *testing.T) {
		fakeHome(t)
		root := newProject(t, "integrations.openspec")
		path := filepath.Join(root, project.ConfigName)
		h := &harness{}
		g := h.guide(strings.Repeat("\n", 20))
		g.Out = &meddler{do: func() { data, _ := os.ReadFile(path); os.WriteFile(path, data, 0o644) }}
		if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, noDiagnosis); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("바뀐 뒤 다시 고르기", func(t *testing.T) {
		fakeHome(t)
		root := newProject(t, "integrations.openspec")
		path := filepath.Join(root, project.ConfigName)
		h := &harness{}
		// pin, roles, engine, openspec by Enter, then Choose again.
		g := h.guide("\n\n\n\n2\n" + strings.Repeat("\n", 20))
		g.Out = &meddler{do: func() {
			data, _ := os.ReadFile(path)
			os.WriteFile(path, append(data, "\n# mine\n"...), 0o644)
		}}
		if _, err := setup.RunGuided(root, scaffold.Options{}, false, g, nil, noDiagnosis); err != nil {
			t.Fatal(err)
		}
		if data, _ := os.ReadFile(path); !strings.Contains(string(data), "# mine") || !strings.Contains(string(data), "[integrations.openspec]") {
			t.Fatalf("orai.toml:\n%s", data)
		}
	})
}
