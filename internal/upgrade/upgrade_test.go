package upgrade

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/tools"
)

func testProject(t *testing.T) *project.Project {
	t.Helper()
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte("schema = 2\nsession = \"t\"\n"), 0o644)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.13.0", "0.12.0", true}, {"0.12.10", "0.12.9", true}, {"0.12.0", "0.12.0", false}, {"v1.0.0", "0.99.0", true}, {"dev", "0.1.0", false}} {
		if Newer(c.a, c.b) != c.want {
			t.Errorf("Newer(%s, %s) != %v", c.a, c.b, c.want)
		}
	}
}

// 시나리오: 새 버전 알림 / 숨김 기간 / 하루 한 번 / 역할 세션과 끄기
func TestCheckAsksOnceADayAndNamesTheHold(t *testing.T) {
	p := testProject(t)
	t.Setenv("ORAI_ROLE", "")
	t.Setenv("ORAI_NO_UPDATE_CHECK", "")
	now := time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
	oldNow, oldLatest := Now, Latest
	t.Cleanup(func() { Now, Latest = oldNow, oldLatest })
	Now = func() time.Time { return now }
	asked := 0
	published := now.Add(-2 * time.Hour)
	Latest = func() (Release, error) {
		asked++
		return Release{Tag: "0.14.0", Published: published}, nil
	}
	c := Check(p, "0.13.0")
	if c.Status != doctor.Healthy || !strings.Contains(c.Reason, "0.14.0 is out") || !strings.Contains(c.NextAction, "orai upgrade --now") {
		t.Fatalf("%+v", c)
	}
	Check(p, "0.13.0")
	if asked != 1 {
		t.Fatalf("asked %d times within a day", asked)
	}
	now = now.Add(25 * time.Hour)
	if c := Check(p, "0.13.0"); asked != 2 || c.NextAction != "`orai upgrade`" {
		t.Fatalf("asked %d, %+v", asked, c)
	}
	if c := Check(p, "0.14.0"); !strings.Contains(c.Reason, "latest release") || c.NextAction != "" {
		t.Fatalf("current: %+v", c)
	}
	t.Setenv("ORAI_ROLE", "dev")
	if c := Check(p, "0.13.0"); c.Status != doctor.NotChecked {
		t.Fatalf("role session: %+v", c)
	}
	t.Setenv("ORAI_ROLE", "")
	t.Setenv("ORAI_NO_UPDATE_CHECK", "1")
	if c := Check(p, "0.13.0"); c.Status != doctor.NotChecked {
		t.Fatalf("off: %+v", c)
	}
	t.Setenv("ORAI_NO_UPDATE_CHECK", "")
	os.Remove(filepath.Join(p.StateDir(), "update-check.json"))
	Latest = func() (Release, error) { return Release{}, errors.New("offline") }
	if c := Check(p, "0.13.0"); c.Status != doctor.NotChecked {
		t.Fatalf("offline: %+v", c)
	}
}

// 시나리오: orai upgrade / --now / 고정된 버전 / --check
func TestRunUpgradesWithMiseThenSetsUp(t *testing.T) {
	p := testProject(t)
	oldMise, oldOrai := Mise, Orai
	t.Cleanup(func() { Mise, Orai = oldMise, oldOrai })
	var calls []string
	code := 0
	Mise = func(dir string, out io.Writer, args ...string) (int, error) {
		calls = append(calls, "mise "+strings.Join(args, " "))
		return code, nil
	}
	Orai = func(dir string, out io.Writer, args ...string) (int, error) {
		calls = append(calls, "orai "+strings.Join(args, " "))
		return 0, nil
	}
	var out bytes.Buffer
	if c, err := Run(p, Options{Now: true}, "latest", nil, []string{"dev"}, &out); err != nil || c != 0 {
		t.Fatal(c, err)
	}
	if strings.Join(calls, "|") != "mise upgrade --minimum-release-age 0s github:oXpace/orai|orai setup" || !strings.Contains(out.String(), "keep the old orai until they reopen") {
		t.Fatalf("calls %v\n%s", calls, out.String())
	}
	calls = nil
	out.Reset()
	if c, _ := Run(p, Options{}, "0.12.0", nil, nil, &out); c != 1 || len(calls) != 0 || !strings.Contains(out.String(), "pins Orai 0.12.0") {
		t.Fatalf("pinned: %d %v %s", c, calls, out.String())
	}
	code = 1
	if c, _ := Run(p, Options{Check: true}, "", nil, nil, &out); c != 1 || calls[0] != "mise upgrade --dry-run-code github:oXpace/orai" || len(calls) != 1 {
		t.Fatalf("check: %d %v", c, calls)
	}
}

// 시나리오(#200): 이름이 비슷한 도구 / 찾지 못한 도구
func TestToolSpecsMatchesKnownInstallNamesOnly(t *testing.T) {
	global := []string{"npm:@colbymchenry/codegraph", "npm:my-codegraph-viewer", "github:fission-ai/openspec", "npm:openspec-lint", "node"}
	specs, missing := ToolSpecs(global, []tools.Tool{tools.OpenSpec, tools.CodeGraph, tools.QMD})
	if strings.Join(specs, " ") != "github:fission-ai/openspec npm:@colbymchenry/codegraph" || strings.Join(missing, " ") != "qmd" {
		t.Fatalf("specs %v, missing %v", specs, missing)
	}
	for _, spec := range []string{"npm:@tobilu/qmd", tools.QMD.Spec, "qmd"} {
		if specs, _ := ToolSpecs([]string{spec}, []tools.Tool{tools.QMD}); len(specs) != 1 {
			t.Errorf("%s was not found", spec)
		}
	}
}

// 시나리오(#200): mise ls 실패
func TestGlobalToolsReportsAFailedMise(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	if _, err := GlobalTools(); err == nil {
		t.Fatal("a missing mise is not an empty config")
	}
	os.WriteFile(filepath.Join(bin, "mise"), []byte("#!/bin/sh\necho 'config not trusted' >&2; exit 1\n"), 0o755)
	if _, err := GlobalTools(); err == nil || !strings.Contains(err.Error(), "config not trusted") {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(bin, "mise"), []byte("#!/bin/sh\necho '{\"qmd\":[],\"node\":[]}'\n"), 0o755)
	if names, err := GlobalTools(); err != nil || strings.Join(names, " ") != "node qmd" {
		t.Fatal(names, err)
	}
}

// 시나리오(#200): openspec update 실패
func TestRunSaysWhenOpenSpecWasNotRefreshed(t *testing.T) {
	p := testProject(t)
	oldMise, oldOrai, oldUpdate := Mise, Orai, UpdateOpenSpec
	t.Cleanup(func() { Mise, Orai, UpdateOpenSpec = oldMise, oldOrai, oldUpdate })
	Mise = func(string, io.Writer, ...string) (int, error) { return 0, nil }
	setups, updates := 0, 0
	Orai = func(string, io.Writer, ...string) (int, error) { setups++; return 0, nil }
	UpdateOpenSpec = func(io.Writer) error { updates++; return errors.New("exit status 1") }
	var out bytes.Buffer
	if code, err := Run(p, Options{Tools: true}, "", []string{"npm:@fission-ai/openspec"}, nil, &out); code != 0 || err != nil ||
		setups != 1 || !strings.Contains(out.String(), "skills were not refreshed (openspec update: exit status 1)") {
		t.Fatalf("%d %v %d %s", code, err, setups, out.String())
	}
	if _, err := Run(p, Options{Tools: true}, "", []string{"npm:openspec-lint"}, nil, &out); err != nil || updates != 1 {
		t.Fatalf("openspec update ran for another tool: %v %d", err, updates)
	}
}

// Run's other paths: a pinned Orai with --tools, nothing to do, --dry-run, and failures.
func TestRunPathsAndFailures(t *testing.T) {
	p := testProject(t)
	oldMise, oldOrai, oldUpdate := Mise, Orai, UpdateOpenSpec
	t.Cleanup(func() { Mise, Orai, UpdateOpenSpec = oldMise, oldOrai, oldUpdate })
	var calls []string
	var miseCode, oraiCode int
	var miseErr, oraiErr error
	Mise = func(dir string, out io.Writer, args ...string) (int, error) {
		calls = append(calls, "mise "+strings.Join(args, " "))
		return miseCode, miseErr
	}
	Orai = func(dir string, out io.Writer, args ...string) (int, error) {
		calls = append(calls, "orai "+strings.Join(args, " "))
		return oraiCode, oraiErr
	}
	UpdateOpenSpec = func(io.Writer) error { calls = append(calls, "openspec update"); return nil }
	run := func(o Options, pinned string, specs ...string) (int, string, error) {
		calls = nil
		var out bytes.Buffer
		code, err := Run(p, o, pinned, specs, nil, &out)
		return code, out.String(), err
	}

	if code, out, err := run(Options{Tools: true}, "0.12.0", tools.CodeGraph.Spec); code != 0 || err != nil || !strings.Contains(out, "pins Orai") ||
		strings.Join(calls, "|") != "mise upgrade "+tools.CodeGraph.Spec+"|orai setup" {
		t.Errorf("pinned with tools: %d %v %v", code, calls, err)
	}
	if code, out, _ := run(Options{Tools: true}, "0.12.0"); code != 0 || len(calls) != 0 || !strings.Contains(out, "Nothing to upgrade") {
		t.Errorf("nothing: %d %v %q", code, calls, out)
	}
	if _, _, err := run(Options{Tools: true}, "", tools.OpenSpec.Spec); err != nil || strings.Join(calls, "|") != "mise upgrade "+Spec+" "+tools.OpenSpec.Spec+"|openspec update|orai setup" {
		t.Errorf("tools: %v %v", calls, err)
	}
	if code, out, _ := run(Options{DryRun: true}, ""); code != 0 || strings.Join(calls, "|") != "mise upgrade --dry-run "+Spec || !strings.Contains(out, "Then: orai setup") {
		t.Errorf("dry run: %d %v %q", code, calls, out)
	}
	if code, out, _ := run(Options{Check: true}, ""); code != 0 || !strings.Contains(out, "Up to date") {
		t.Errorf("check: %d %q", code, out)
	}
	oraiCode = 1
	if code, _, err := run(Options{}, ""); code != 1 || err != nil {
		t.Errorf("setup's exit code: %d %v", code, err)
	}
	oraiErr = errors.New("no orai")
	if code, _, err := run(Options{}, ""); code != 1 || err == nil {
		t.Errorf("no orai: %d %v", code, err)
	}
	// A failed upgrade does not go on to setup.
	miseCode = 2
	if code, _, err := run(Options{}, ""); code != 1 || err == nil || len(calls) != 1 {
		t.Errorf("mise failed: %d %v %v", code, calls, err)
	}
	miseErr = errors.New("not found")
	if code, _, err := run(Options{}, ""); code != 1 || err == nil || !strings.Contains(err.Error(), "install mise") {
		t.Errorf("no mise: %d %v", code, err)
	}
}

func TestGlobalToolsReadsMise(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	fake := func(script string) {
		if err := os.WriteFile(filepath.Join(bin, "mise"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fake(`echo '{"npm:b":[],"a":[]}'`)
	if names, err := GlobalTools(); err != nil || strings.Join(names, " ") != "a npm:b" {
		t.Errorf("%v %v", names, err)
	}
	fake("echo broken")
	if _, err := GlobalTools(); err == nil {
		t.Error("output that is not JSON is not an empty config")
	}
}
