package runtime

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeOpenSpecList puts an `openspec` first on PATH whose `list --json` answers with
// listing (or fails when fail is set) and counts its runs in the returned file.
func fakeOpenSpecList(t *testing.T, listing string, fail bool) string {
	t.Helper()
	bin := t.TempDir()
	body := "cat <<'JSON'\n" + listing + "\nJSON\n"
	if fail {
		body = "echo 'config is broken' >&2\nexit 1\n"
	}
	script := "#!/bin/sh\necho run >> '" + bin + "/runs'\nif [ \"$1\" = list ]; then\n" + body + "fi\n"
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return filepath.Join(bin, "runs")
}

// Contract tests for add-work-status-view (openspec work-status).

// Scenario: 병합 전 진행 / JSON
func TestStatusShowsTheChangesInProgressInTheRolesWorktree(t *testing.T) {
	clearOraiEnv(t)
	p := writeProject(t, t.TempDir(), twoRoles+"\n[integrations.openspec]\n")
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	runs := fakeOpenSpecList(t, `{"changes":[{"name":"add-x","completedTasks":2,"totalTasks":5,"status":"in-progress"},
{"name":"fix-y","completedTasks":0,"totalTasks":3,"status":"in-progress"},
{"name":"done-z","completedTasks":4,"totalTasks":4,"status":"complete"}]}`, false)

	var table bytes.Buffer
	if err := StatusRole(p, "lead", &table); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(table.String(), "  작업    add-x 2/5 · fix-y 0/3\n") {
		t.Fatalf("table:\n%s", table.String())
	}

	if err := os.Remove(runs); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Status(p, &out); err != nil {
		t.Fatal(err)
	}
	var all []map[string]any
	if err := json.Unmarshal(out.Bytes(), &all); err != nil || len(all) != 2 {
		t.Fatalf("%v: %s", err, out.String())
	}
	for _, item := range all {
		changes, _ := item["changes"].([]any)
		first, _ := changes[0].(map[string]any)
		if len(changes) != 2 || first["name"] != "add-x" || first["completed"] != 2.0 || first["total"] != 5.0 {
			t.Fatalf("%s changes = %v", item["role"], item["changes"])
		}
		for _, field := range []string{"role", "provider", "worktree", "running", "session_id", "delivery_ready", "last_error"} {
			if _, ok := item[field]; !ok {
				t.Fatalf("%s lost the field %s", item["role"], field)
			}
		}
	}
	// Both roles work in the project folder: one run serves them.
	if data, _ := os.ReadFile(runs); strings.Count(string(data), "run") != 1 {
		t.Fatalf("openspec ran %q", data)
	}
}

// Scenario: OpenSpec 실패 / 진행 중인 change가 없음 / OpenSpec을 쓰지 않음
func TestStatusTellsAFailedReadFromNoWork(t *testing.T) {
	clearOraiEnv(t)
	p := writeProject(t, t.TempDir(), twoRoles+"\n[integrations.openspec]\n")
	if err := os.MkdirAll(filepath.Join(p.Root, "openspec"), 0o755); err != nil {
		t.Fatal(err)
	}
	table := func() string {
		t.Helper()
		var out bytes.Buffer
		if err := StatusRole(p, "lead", &out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	fakeOpenSpecList(t, "", true)
	if got := table(); !strings.Contains(got, "  작업    확인 못 함 (config is broken)\n") {
		t.Fatalf("failure:\n%s", got)
	}
	var out bytes.Buffer
	if err := StatusOf(p, "lead", &out); err != nil || !strings.Contains(out.String(), `"changes_error": "config is broken"`) || strings.Contains(out.String(), `"changes":`) {
		t.Fatalf("json: %v %s", err, out.String())
	}

	fakeOpenSpecList(t, `{"changes":[]}`, false)
	if got := table(); !strings.Contains(got, "  작업    -\n") {
		t.Fatalf("no work:\n%s", got)
	}

	plain := writeProject(t, t.TempDir(), twoRoles)
	var none bytes.Buffer
	if err := StatusRole(plain, "lead", &none); err != nil || strings.Contains(none.String(), "작업") {
		t.Fatalf("without OpenSpec: %v\n%s", err, none.String())
	}
}
