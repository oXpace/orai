package roleenv

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// 시나리오: 사용자가 고른 다른 mise 환경과 합친다
func TestSelectionPutsTheRoleLast(t *testing.T) {
	roles := []string{"engineer", "reviewer"}
	if got := Selection([]string{"ci", "reviewer", "", "local"}, roles, "engineer"); !reflect.DeepEqual(got, []string{"ci", "local", "engineer"}) {
		t.Fatalf("selection: %v", got)
	}
	if got := MiseEnv("", roles, "engineer"); got != "engineer" {
		t.Fatalf("empty caller: %q", got)
	}
	if got := MiseEnv("staging,reviewer", roles, "engineer"); got != "staging,engineer" {
		t.Fatalf("caller with another role: %q", got)
	}
	text := MisercText(MisercEnv([]byte(`env = ["ci", "engineer"]`)), roles, "engineer")
	if !strings.Contains(text, `env = ["ci", "engineer"]`) || !strings.Contains(text, "orai:generated") {
		t.Fatalf("miserc: %s", text)
	}
}

// 시나리오: 신원 키는 Orai가 덮는다
func TestMergeKeepsOraiIdentity(t *testing.T) {
	base := []string{"PATH=/bin", "ORAI_ROLE=engineer", "AM_ME=engineer", "KEEP=1"}
	got := Merge(base, map[string]string{"PATH": "/mise/bin:/bin", "ORAI_ROLE": "lead", "AMQ_X": "y", "API_URL": "u"})
	want := []string{"ORAI_ROLE=engineer", "AM_ME=engineer", "KEEP=1", "API_URL=u", "PATH=/mise/bin:/bin"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("merge:\n%v\nwant\n%v", got, want)
	}
	if keys := ReservedKeys([]byte("[env]\nORAI_ROLE = \"x\"\nAPI = \"y\"\nAMQ_ROOT = \"z\"\n")); !reflect.DeepEqual(keys, []string{"AMQ_ROOT", "ORAI_ROLE"}) {
		t.Fatalf("reserved: %v", keys)
	}
}

// 시나리오: 겹치는 mise 설정은 알리기만 한다
func TestOverlapsFindTheSameEnvironmentElsewhere(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MISE_CONFIG_DIR", "")
	parent := t.TempDir()
	root := filepath.Join(parent, "app")
	os.MkdirAll(root, 0o755)
	os.MkdirAll(filepath.Join(home, ".config", "mise"), 0o755)
	os.WriteFile(filepath.Join(home, ".config", "mise", "config.engineer.toml"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(parent, "mise.engineer.toml"), []byte(""), 0o644)
	os.WriteFile(filepath.Join(root, "mise.engineer.toml"), []byte(""), 0o644) // the role's own: not an overlap
	found := Overlaps(root, home, "engineer")
	if len(found) != 2 || !strings.HasSuffix(found[0], "config.engineer.toml") || found[1] != filepath.Join(parent, "mise.engineer.toml") {
		t.Fatalf("overlaps: %v", found)
	}
	if !Platform("macos") || !Platform("linux-arm64") || Platform("engineer") {
		t.Fatal("platform names")
	}
}

func TestResolveDropsMiseYes(t *testing.T) {
	var seen []string
	old := Run
	Run = func(dir string, env []string, args ...string) ([]byte, error) {
		seen = env
		return []byte(`{"A":"1"}`), nil
	}
	defer func() { Run = old }()
	values, err := Resolve(".", []string{"MISE_YES=1", "MISE_ENV=engineer"})
	if err != nil || values["A"] != "1" || len(seen) != 1 || seen[0] != "MISE_ENV=engineer" {
		t.Fatalf("values %v err %v env %v", values, err, seen)
	}
}
