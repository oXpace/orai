package tools

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/shelf"
)

func testProject(t *testing.T, extra string) *project.Project {
	t.Helper()
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte("schema = 2\nsession = \"t\"\n\n[integrations.openspec]\n\n[integrations.codegraph]\n"+extra), 0o644)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func swap(t *testing.T, look func(string) (string, error), mise func(string, ...string) (string, error)) *[]string {
	t.Helper()
	oldLook, oldMise, oldShims := LookPath, Mise, Shims
	t.Cleanup(func() { LookPath, Mise, Shims = oldLook, oldMise, oldShims })
	var calls []string
	LookPath = look
	Mise = func(dir string, args ...string) (string, error) {
		calls = append(calls, strings.Join(args, " "))
		return mise(dir, args...)
	}
	Shims = func() string { return "/mise/shims" }
	t.Setenv("PATH", os.Getenv("PATH"))
	return &calls
}

// 시나리오: 없는 도구를 mise 전역으로 설치한다 / 이미 있는 도구는 그대로 둔다
func TestSetupInstallsOnlyMissingToolsWithMise(t *testing.T) {
	p := testProject(t, "")
	have := map[string]bool{"mise": true, "codegraph": true}
	calls := swap(t, func(name string) (string, error) {
		if have[name] {
			return "/bin/" + name, nil
		}
		return "", errors.New("missing")
	}, func(dir string, args ...string) (string, error) {
		if args[2] == OpenSpec.Spec {
			return "attestation verification failed", errors.New("exit 1")
		}
		return "", nil
	})
	got := SetupStep(p)
	if strings.Join(*calls, "|") != "use -g "+OpenSpec.Spec+"|use -g "+OpenSpec.Fallback ||
		!strings.Contains(got, "openspec ("+OpenSpec.Fallback+")") || strings.Contains(got, "codegraph") {
		t.Fatalf("calls %v, line %q", *calls, got)
	}
	if !strings.HasPrefix(os.Getenv("PATH"), "/mise/shims") {
		t.Fatal("later steps would not find the new tool")
	}
	have["openspec"] = true
	if got := SetupStep(p); got != "tools: present" {
		t.Fatal(got)
	}
	// QMD only when it is the engine.
	if tools := Wanted(testProject(t, "\n[integrations.shelf]\nengine = \"qmd\"\n")); len(tools) != 3 || tools[2].Spec != doctor.SpecQMD {
		t.Fatalf("wanted %v", tools)
	}
}

// A project from 0.6 names no engine and has an index: QMD is still its tool (#198).
func TestWantedFollowsTheEngineInEffect(t *testing.T) {
	p := testProject(t, "\n[integrations.shelf]\ncollections = { docs = \"docs\" }\n")
	hasQMD := func() bool {
		return slices.ContainsFunc(Wanted(p), func(t Tool) bool { return t.Binary == "qmd" })
	}
	if hasQMD() {
		t.Fatal("QMD without an index")
	}
	s := shelf.NewSettings(p)
	for _, path := range []string{s.DB, s.ConfigFile} {
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, nil, 0o644)
	}
	if !hasQMD() {
		t.Fatal("the existing index was not seen")
	}
}

func TestSetupWithoutMiseSaysSo(t *testing.T) {
	p := testProject(t, "")
	calls := swap(t, func(string) (string, error) { return "", errors.New("missing") },
		func(string, ...string) (string, error) { return "", nil })
	if got := SetupStep(p); !strings.Contains(got, "mise is not installed") || len(*calls) != 0 {
		t.Fatalf("%q %v", got, *calls)
	}
}

// 시나리오: npm -g 사본이 PATH 앞에 있다
func TestPathCheckNamesAnNpmCopyInsideANodeVersion(t *testing.T) {
	p := testProject(t, "")
	swap(t, func(name string) (string, error) {
		switch name {
		case "openspec":
			return "/Users/x/.local/share/mise/installs/node/22.1.0/bin/openspec", nil
		case "mise", "orai", "codegraph":
			return "/mise/shims/" + name, nil
		}
		return "", errors.New("missing")
	}, func(dir string, args ...string) (string, error) { return "/mise/installs/" + args[1], nil })
	c := PathCheck(p)
	if c.Status != doctor.Degraded || !strings.Contains(c.Reason, "inside Node 22.1.0") ||
		!strings.Contains(c.NextAction, "/Users/x/.local/share/mise/installs/node/22.1.0/bin/npm rm -g @fission-ai/openspec") {
		t.Fatalf("%+v", c)
	}
}

func TestPathCheckNamesAnotherCopyBeforeMise(t *testing.T) {
	p := testProject(t, "")
	swap(t, func(name string) (string, error) {
		if name == "codegraph" {
			return "/usr/local/bin/codegraph", nil
		}
		return "/mise/shims/" + name, nil
	}, func(dir string, args ...string) (string, error) { return "/mise/installs/" + args[1], nil })
	c := PathCheck(p)
	if c.Status != doctor.Degraded || !strings.Contains(c.Reason, "/usr/local/bin/codegraph before mise's") {
		t.Fatalf("%+v", c)
	}
}
