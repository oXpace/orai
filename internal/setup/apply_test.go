package setup

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
)

// 시나리오: 고른 항목만 적용 / 사용자 폴더 / 미리 보기 / 묻는 흔적
func TestApplyIDsAppliesOnlyWhatIsNamed(t *testing.T) {
	root, home := t.TempDir(), t.TempDir()
	saved := scaffold.Home
	t.Cleanup(func() { scaffold.Home = saved })
	scaffold.Home = func() (string, error) { return home, nil }
	projectSkill := filepath.Join(root, ".agents", "skills", "amq-cli")
	userSkill := filepath.Join(home, ".agents", "skills", "amq-cli")
	for _, dir := range []string{projectSkill, userSkill} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("x"), 0o644)
	}
	stale := filepath.Join(root, "stale.pid")
	os.WriteFile(stale, []byte("1"), 0o644)
	other := filepath.Join(root, "other.pid")
	os.WriteFile(other, []byte("1"), 0o644)
	leftovers := []Leftover{
		{ID: "stale-left", Plan: "move stale.pid", Apply: func(run *backup.Run) error { return run.Move(stale) }},
		{ID: "other-left", Plan: "move other.pid", Apply: func(run *backup.Run) error { return run.Move(other) }},
		{ID: "asks", Plan: "choose", Choose: func(*Guide) (Leftover, error) { return Leftover{}, errors.New("no") }},
	}
	var out bytes.Buffer
	projectID := "overlap:.agents/skills/amq-cli"
	userID := "overlap:~/.agents/skills/amq-cli"

	for _, tc := range []struct {
		ids  []string
		want string
	}{{[]string{"nope"}, "nothing to apply"}, {[]string{"asks"}, "needs an answer"}, {[]string{userID}, "--user-scope"}, {nil, "needs IDs"}} {
		if code, err := ApplyIDs(root, "test", tc.ids, leftovers, false, false, project.Next{}, &out); code != 2 || err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%v: %d %v", tc.ids, code, err)
		}
	}
	if code, err := ApplyIDs(root, "test", []string{"stale-left", projectID}, leftovers, true, false, project.Next{}, &out); code != 0 || err != nil ||
		!strings.Contains(out.String(), "would apply stale-left") {
		t.Fatalf("dry run: %d %v %s", code, err, out.String())
	}
	if _, err := os.Stat(stale); err != nil {
		t.Fatal("a dry run changed something")
	}
	out.Reset()
	code, err := ApplyIDs(root, "test", []string{"stale-left", projectID}, leftovers, false, false, project.Next{}, &out)
	if code != 0 || err != nil {
		t.Fatalf("apply: %d %v %s", code, err, out.String())
	}
	for path, gone := range map[string]bool{stale: true, projectSkill: true, other: false, userSkill: false} {
		if _, err := os.Stat(path); (err != nil) != gone {
			t.Fatalf("%s: gone=%v, want %v", path, err != nil, gone)
		}
	}
	runs, _ := backup.List(root)
	if len(runs) != 1 || !strings.Contains(out.String(), "orai setup --restore "+runs[0].Stamp) {
		t.Fatalf("backup runs %+v, out %s", runs, out.String())
	}
	if code, err := ApplyIDs(root, "test", []string{userID}, leftovers, false, true, project.Next{}, &out); code != 0 || err != nil {
		t.Fatalf("user scope: %d %v", code, err)
	}
	if _, err := os.Stat(userSkill); err == nil {
		t.Fatal("--user-scope did not remove the user's item")
	}
}
