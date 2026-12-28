package roleenv

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// team is a project whose role lead works in the project folder and dev in its own
// worktree, which selects dev's environment.
func team(t *testing.T) *project.Project {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("MISE_CONFIG_DIR", "")
	t.Setenv("MISE_PARANOID", "")
	t.Setenv("MISE_ENV", "")
	put(t, filepath.Join(root, ".worktrees", "dev", Miserc), MisercText(nil, []string{"dev", "lead"}, "dev"))
	return &project.Project{Root: root, Config: &config.Config{Roles: map[string]config.Role{
		"lead": {Name: "lead", Provider: "codex", Worktree: "."},
		"dev":  {Name: "dev", Provider: "claude", Worktree: ".worktrees/dev"},
	}}}
}

func put(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeMise answers mise with run and returns the calls as "<folder> <args>", the
// folder relative to root.
func fakeMise(t *testing.T, root string, run func(call string) (string, error)) *[]string {
	t.Helper()
	oldRun, oldAvailable := Run, Available
	t.Cleanup(func() { Run, Available = oldRun, oldAvailable })
	Available = func() bool { return true }
	calls := &[]string{}
	Run = func(dir string, env []string, args ...string) ([]byte, error) {
		for _, kv := range env {
			if strings.HasPrefix(kv, "MISE_YES=") && args[0] != "trust" {
				t.Errorf("mise %v got %s: it would trust on the user's behalf", args, kv)
			}
		}
		rel, _ := filepath.Rel(root, dir)
		call := rel + " " + strings.Join(args, " ")
		*calls = append(*calls, call)
		out, err := run(call)
		return []byte(out), err
	}
	return calls
}

func TestSetupTrustsOnceAndInstallsEachWorktreesTools(t *testing.T) {
	p := team(t)
	t.Setenv("MISE_YES", "1")
	calls := fakeMise(t, p.Root, func(call string) (string, error) {
		if call == ". env --json" {
			return "", errors.New("mise.toml is not trusted")
		}
		return "{}", nil
	})
	got := SetupStep(p)
	if want := "role environments: trusted the project's mise config; tools installed for dev"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if want := ". env --json|. trust|.worktrees/dev install"; strings.Join(*calls, "|") != want {
		t.Errorf("calls %q, want %q", *calls, want)
	}
}

func TestSetupSaysWhichRolesToolsWereNotInstalled(t *testing.T) {
	p := team(t)
	calls := fakeMise(t, p.Root, func(call string) (string, error) {
		switch call {
		case ". env --json":
			return "", errors.New("mise.toml is not trusted")
		case ". trust":
			return "", errors.New("no")
		case ".worktrees/dev install":
			return "", errors.New("node@99 not found\nmore")
		}
		return "{}", nil
	})
	got := SetupStep(p)
	if want := "role environments: mise install failed for dev (node@99 not found) (see `orai doctor`)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if len(*calls) != 3 {
		t.Errorf("calls %q", *calls)
	}
}

func TestSetupLeavesAConfigErrorAlone(t *testing.T) {
	p := team(t)
	calls := fakeMise(t, p.Root, func(call string) (string, error) {
		if call == ". env --json" {
			return "", errors.New("invalid TOML")
		}
		return "{}", nil
	})
	SetupStep(p)
	if strings.Contains(strings.Join(*calls, "|"), "trust") {
		t.Errorf("trusted a config that is not the problem: %q", *calls)
	}
}

// 시나리오: 신원 키 / 겹치는 파일, and the two states a person has to fix
func TestCheckSaysWhatKeepsARoleFromItsEnvironment(t *testing.T) {
	find := func(t *testing.T, checks []doctor.Check, role string) doctor.Check {
		t.Helper()
		for _, c := range checks {
			if c.Component == Component(role) {
				return c
			}
		}
		t.Fatalf("no check for %s in %+v", role, checks)
		return doctor.Check{}
	}
	ok := func(string) (string, error) { return "{}", nil }
	for name, tc := range map[string]struct {
		prepare      func(t *testing.T, p *project.Project)
		mise         func(call string) (string, error)
		status       string
		reason, next string
	}{
		"ready": {func(*testing.T, *project.Project) {}, ok, doctor.Healthy, "no mise.dev.toml yet", ""},
		"identity variable": {func(t *testing.T, p *project.Project) {
			put(t, filepath.Join(p.Root, "mise.dev.toml"), "[env]\nORAI_ROLE = \"lead\"\nAM_ME = \"lead\"\nOK = \"1\"\n")
		}, ok, doctor.Degraded, "sets AM_ME, ORAI_ROLE,", "remove them from mise.dev.toml"},
		"not selected": {func(t *testing.T, p *project.Project) {
			put(t, filepath.Join(p.Root, ".worktrees", "dev", Miserc), "env = [\"other\"]\n")
		}, ok, doctor.Degraded, "does not select the environment dev", "orai setup"},
		"not trusted": {func(*testing.T, *project.Project) {}, func(call string) (string, error) {
			return "", errors.New("mise.toml\nnot trusted")
		}, doctor.Degraded, "mise.toml not trusted", "mise trust"},
		"the same name in the user's config": {func(t *testing.T, p *project.Project) {
			put(t, filepath.Join(os.Getenv("HOME"), ".config", "mise", "config.dev.toml"), "")
		}, ok, doctor.Healthy, "config.dev.toml", "orai role rename"},
	} {
		t.Run(name, func(t *testing.T) {
			p := team(t)
			tc.prepare(t, p)
			fakeMise(t, p.Root, tc.mise)
			c := find(t, Check(p), "dev")
			if c.Status != tc.status || !strings.Contains(c.Reason, tc.reason) || !strings.Contains(c.NextAction, tc.next) {
				t.Fatalf("%+v", c)
			}
		})
	}
}

func TestNothingIsAskedOfAMissingMise(t *testing.T) {
	p := team(t)
	calls := fakeMise(t, p.Root, func(string) (string, error) { return "{}", nil })
	Available = func() bool { return false }
	if Check(p) != nil || !strings.Contains(SetupStep(p), "mise is not installed") || len(*calls) != 0 {
		t.Fatalf("calls %q", *calls)
	}
}
