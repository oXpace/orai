package scaffold_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
)

// fakeLifecycle puts an `openspec` first on PATH that prints out for
// `lifecycle actions --json`, or nothing at all on PATH when out is "".
func fakeLifecycle(t *testing.T, out string, code string) {
	t.Helper()
	bin := t.TempDir()
	if out != "" {
		script := "#!/bin/sh\n[ \"$1 $2 $3\" = 'lifecycle actions --json' ] || exit 9\ncat <<'JSON'\n" + out + "\nJSON\nexit " + code + "\n"
		if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
}

type listed map[string]any

// hooks is Orai's actions as OpenSpec lists them, with instructions replaced when old.
func hooks(old bool) []listed {
	var out []listed
	for _, a := range scaffold.LifecycleActions() {
		text := a.Instructions
		if old {
			text = "예전 지시"
		}
		out = append(out, listed{"hook": a.Hook, "actions": []listed{{"id": a.ID, "mode": a.Mode, "title": "t", "instructions": text}}})
	}
	return out
}

func listing(t *testing.T, project []listed, presets ...listed) string {
	t.Helper()
	if project == nil {
		project = []listed{}
	}
	d := listed{"root": listed{"path": "/p"}, "hooks": project}
	if presets != nil {
		d["presets"] = presets
	}
	data, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func overlap(ids ...string) listed {
	var issues []string
	for _, id := range ids {
		issues = append(issues, "The action '"+id+"' is in both /coll/team.yaml and /p/openspec/config.yaml.")
	}
	return listed{"name": "team", "error": listed{"message": "Invalid lifecycle config", "issues": issues, "fix": "Rename or remove them in one of these files."}}
}

// The guide shows the actions to copy into a project's or a preset's own lifecycle.
func TestTheGuideShowsTheLifecycleActions(t *testing.T) {
	guide, err := os.ReadFile("../../docs/operations.md")
	if err != nil {
		t.Fatal(err)
	}
	_, actions, _ := strings.Cut(scaffold.Template("openspec-lifecycle.yaml"), "lifecycle:\n")
	if actions == "" || !strings.Contains(string(guide), "```yaml\n"+actions+"```") {
		t.Fatal("docs/operations.md (OpenSpec) does not show the actions of openspec-lifecycle.yaml")
	}
}

func TestLifecycleActionsAreTheTemplates(t *testing.T) {
	got := scaffold.LifecycleActions()
	if len(got) != 2 || got[0].ID != "orai-report" || got[0].Hook != "change.apply.completed" || got[1].ID != "orai-docs" || got[1].Hook != "change.archive.before" {
		t.Fatalf("%+v", got)
	}
	for _, a := range got {
		if a.Mode != "auto" || strings.Count(a.Instructions, "\n") < 1 || strings.HasPrefix(a.Instructions, " ") || strings.HasSuffix(a.Instructions, "\n") ||
			!strings.Contains(scaffold.Template("openspec-lifecycle.yaml"), strings.Split(a.Instructions, "\n")[1]) {
			t.Errorf("%+v", a)
		}
	}
}

// 시나리오: preset이 Orai 동작을 준다 / 동작이 없는 preset / preset을 읽지 못한다
// Setup, doctor's guidance and a second setup have to agree, whatever OpenSpec says.
func TestTheBlockStaysOutOfAProjectWhosePresetGivesTheActions(t *testing.T) {
	const presets = "presets:\n  - path: /coll\n    use: [team]\n\ncontext: |\n  우리 규칙\n"
	block := "\n" + scaffold.Markers["hash"].Begin + "\n" + scaffold.Template("openspec-lifecycle.yaml") + scaffold.Markers["hash"].End + "\n"
	empty := "\n" + scaffold.Markers["hash"].Begin + "\nskillsScope: project\n" + scaffold.Markers["hash"].End + "\n"
	other := listed{"name": "team", "hooks": []listed{{"hook": "change.apply.before", "actions": []listed{{"id": "theirs", "mode": "auto", "instructions": "x"}}}}}
	gives := listed{"name": "team", "hooks": hooks(false)}
	for name, c := range map[string]struct {
		before, out, code, after string
		note                     bool
	}{
		"overlap":            {presets + block, listing(t, hooks(false), overlap("orai-report", "orai-docs")), "0", presets, false},
		"one overlaps":       {presets + block, listing(t, hooks(false), overlap("orai-docs")), "0", presets, false},
		"after extract":      {presets + empty, listing(t, nil, gives), "0", presets + "\nskillsScope: project\n", false},
		"no block":           {presets, listing(t, nil, gives), "0", presets, false},
		"no actions":         {presets, `{"hooks":[],"presets":[]}`, "0", presets + block, false},
		"other actions":      {presets, listing(t, nil, other), "0", presets + block, false},
		"other overlap":      {presets + block, listing(t, hooks(false), overlap("theirs")), "0", presets + block, false},
		"hidden by an error": {presets, listing(t, nil, overlap("theirs")), "0", presets, true},
		"unreadable preset":  {presets + block, `{"status":[{"message":"not on this machine","fix":"add it"}]}`, "1", presets + block, true},
		"old OpenSpec":       {presets + block, listing(t, hooks(false)), "0", presets + block, true},
		"no OpenSpec":        {presets + empty, "", "0", presets + empty, true},
	} {
		t.Run(name, func(t *testing.T) {
			root := resolvePath(t, t.TempDir())
			actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
			mustApply(t, root, actions)
			path := filepath.Join(root, scaffold.OpenSpecConfig)
			os.WriteFile(path, []byte(c.before), 0o644)
			fakeLifecycle(t, c.out, c.code)
			for i := 0; i < 2; i++ {
				actions, notes, err := scaffold.Plan(root, scaffold.Options{})
				if err != nil {
					t.Fatal(err)
				}
				mustApply(t, root, actions)
				if data, _ := os.ReadFile(path); string(data) != c.after {
					t.Fatalf("run %d:\n%s\nwant:\n%s", i+1, data, c.after)
				}
				if got := strings.Contains(strings.Join(notes, "\n"), "links presets"); got != c.note {
					t.Fatalf("notes: %v", notes)
				}
			}
			if check := scaffold.Diagnose(root); check.Status != doctor.Healthy {
				t.Fatalf("%+v", check)
			}
		})
	}
}

// OpenSpec is asked only when the config links presets.
func TestWithoutPresetsOpenSpecIsNotAsked(t *testing.T) {
	root := resolvePath(t, t.TempDir())
	actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
	mustApply(t, root, actions)
	fakeLifecycle(t, `{"status":[{"message":"broken"}]}`, "1")
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if checks := scaffold.LifecycleChecks(p); checks != nil {
		t.Fatalf("%+v", checks)
	}
	if actions, notes := mustPlan(t, root, "minimal", scaffold.DefaultBranch); strings.Contains(strings.Join(notes, "\n"), "preset") {
		t.Fatalf("%v %v", actions, notes)
	}
}

// 시나리오: 동작이 빠지는 change / 낡은 preset / 이름이 겹친다 / preset을 읽지 못한다
func TestLifecycleChecksWithPresets(t *testing.T) {
	const presets = "presets:\n  - path: /coll\n    use: [team]\n"
	block := "\n" + scaffold.Markers["hash"].Begin + "\n" + scaffold.Template("openspec-lifecycle.yaml") + scaffold.Markers["hash"].End + "\n"
	gives := listed{"name": "team", "hooks": hooks(false)}
	for name, c := range map[string]struct {
		config, out, code string
		changes           map[string]string
		status, say, next string
	}{
		"given":             {presets, listing(t, nil, gives), "0", map[string]string{"a": "preset: team\n"}, doctor.Healthy, "team", ""},
		"in the project":    {presets + block, `{"hooks":[],"presets":[]}`, "0", map[string]string{"a": "schema: spec-driven\n"}, doctor.Healthy, "", ""},
		"change without it": {presets, listing(t, nil, gives), "0", map[string]string{"a": "preset: 'team'\n", "b": "schema: spec-driven\n", "archive/c": "schema: x\n"}, doctor.Degraded, "b", "preset: team"},
		"old text":          {presets, listing(t, nil, listed{"name": "team", "hooks": hooks(true)}), "0", nil, doctor.Degraded, "orai-report, orai-docs", "docs/operations.md"},
		"one missing":       {presets, listing(t, nil, listed{"name": "team", "hooks": hooks(false)[:1]}), "0", nil, doctor.Degraded, "orai-docs", "docs/operations.md"},
		"overlap, block":    {presets + block, listing(t, hooks(false), overlap("orai-docs")), "0", nil, doctor.Degraded, "team", "orai setup"},
		"overlap, own":      {presets + "lifecycle:\n  actions: {}\n", listing(t, hooks(false), overlap("orai-docs")), "0", nil, doctor.Degraded, "team", "Rename or remove"},
		"overlap of others": {presets + block, listing(t, hooks(false), overlap("theirs")), "0", nil, doctor.Degraded, "theirs", "Rename or remove"},
		"unreadable preset": {presets, `{"status":[{"message":"not on this machine","fix":"add it"}]}`, "1", nil, doctor.Degraded, "not on this machine", "add it"},
		"old OpenSpec":      {presets, listing(t, nil), "0", nil, doctor.NotChecked, "", "orai upgrade --tools"},
		"unreadable output": {presets, "what", "1", nil, doctor.NotChecked, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := resolvePath(t, t.TempDir())
			actions, _ := mustPlan(t, root, "minimal", scaffold.DefaultBranch)
			mustApply(t, root, actions)
			os.WriteFile(filepath.Join(root, scaffold.OpenSpecConfig), []byte(c.config), 0o644)
			for change, text := range c.changes {
				dir := filepath.Join(root, "openspec/changes", change)
				os.MkdirAll(dir, 0o755)
				os.WriteFile(filepath.Join(dir, ".openspec.yaml"), []byte(text), 0o644)
			}
			fakeLifecycle(t, c.out, c.code)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			checks := scaffold.LifecycleChecks(p)
			if len(checks) != 1 || checks[0].Component != "openspec.lifecycle" || checks[0].Status != c.status ||
				!strings.Contains(checks[0].Reason, c.say) || !strings.Contains(checks[0].NextAction, c.next) {
				t.Fatalf("%+v", checks)
			}
		})
	}
}
