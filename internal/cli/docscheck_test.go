package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
)

// workedOn is a project whose table maps src/ and lib/ to documents, with dev in a
// worktree of its own on a branch, and a function that commits files there.
func workedOn(t *testing.T) (*project.Project, string, func(message string, files map[string]string)) {
	t.Helper()
	clearEnv(t)
	p := newProject(t, t.TempDir())
	put := func(dir, rel, text string) {
		t.Helper()
		file := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitRun(t, p.Root, "init", "-q", "-b", "trunk")
	toml, err := os.ReadFile(filepath.Join(p.Root, project.ConfigName))
	if err != nil {
		t.Fatal(err)
	}
	put(p.Root, project.ConfigName, string(toml)+"\n[docs]\nignore = [\"**/*_test.go\"]\n[docs.owners]\n\"src/**\" = [\"docs/guide.md#Run\", \"README.md\"]\n\"lib/**\" = [\"docs/lib.md\"]\n")
	put(p.Root, ".gitignore", "/.orai/\n/.agent-mail/\n/.worktrees/\n")
	put(p.Root, "docs/guide.md", "# Guide\n\n## Run\n\nrun\n\n## Check\n\ncheck\n")
	put(p.Root, "docs/lib.md", "lib\n")
	put(p.Root, "README.md", "readme\n")
	put(p.Root, "src/a.go", "1\n")
	put(p.Root, "lib/a.go", "1\n")
	put(p.Root, "openspec/changes/add-x/tasks.md", "- [ ] 1.1 x\n")
	p, err = project.Load(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	gitRun(t, p.Root, "add", "-A")
	gitRun(t, p.Root, "commit", "-q", "-m", "project")
	// lib/ was already behind its document before this work.
	put(p.Root, "lib/a.go", "2\n")
	gitRun(t, p.Root, "commit", "-q", "-am", "lib")
	work := filepath.Join(p.Root, ".worktrees", "work")
	gitRun(t, p.Root, "worktree", "add", "-q", "-b", "work", work)
	t.Chdir(work)
	asRole(t, p, "dev")
	return p, work, func(message string, files map[string]string) {
		t.Helper()
		for rel, text := range files {
			put(work, rel, text)
		}
		if message != "" {
			gitRun(t, work, "add", "-A")
			gitRun(t, work, "commit", "-q", "-m", message)
		}
	}
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func todoFor(t *testing.T, p *project.Project) string {
	t.Helper()
	sent, err := mail.Root(p.MailRoot()).Send("lead", []string{"dev"}, "todo: a\n\n본문", mail.SendOptions{Kind: "todo", Thread: "todo/a"})
	if err != nil {
		t.Fatal(err)
	}
	return sent.ID
}

func docsLine(out string) string {
	for line := range strings.Lines(out) {
		if strings.HasPrefix(line, "문서 확인:") {
			return line
		}
	}
	return ""
}

func TestReviewNamesTheDocumentsThisWorkLeftUnchecked(t *testing.T) {
	_, _, commit := workedOn(t)
	if r := run("", "review", "lead", "add-x"); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("this work changed nothing: %+v", r)
	}
	commit("tests only", map[string]string{"src/a_test.go": "1\n"})
	if r := run("", "review", "lead", "add-x"); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("ignored paths: %+v", r)
	}
	commit("code", map[string]string{"src/a.go": "2\n"})
	r := run("", "review", "lead", "add-x")
	line := docsLine(r.out)
	if r.code != 0 || !strings.Contains(line, "docs/guide.md#Run") || !strings.Contains(line, "README.md") || strings.Contains(line, "lib.md") {
		t.Fatalf("%+v", r)
	}
	r = run("", "review", "lead", "add-x", "--json")
	var sent struct {
		ID   string   `json:"id"`
		Docs []string `json:"docs_to_check"`
	}
	if err := json.Unmarshal([]byte(r.out), &sent); err != nil || r.code != 0 || sent.ID == "" || strings.Join(sent.Docs, " ") != "README.md docs/guide.md#Run" {
		t.Fatalf("%v %+v", err, r)
	}
	// What is reviewed is not what this worktree holds: nothing to say about it.
	for _, argv := range [][]string{{"--commit", "HEAD~1"}, {"--target", "https://example.com/1"}} {
		if r := run("", append([]string{"review", "lead", "add-x"}, argv...)...); r.code != 0 || docsLine(r.out) != "" {
			t.Fatalf("%v: %+v", argv, r)
		}
	}
	commit("README\n\nDocs-Checked: docs/guide.md#Run", map[string]string{"README.md": "readme, corrected\n"})
	if r := run("", "review", "lead", "add-x"); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("both were seen to: %+v", r)
	}
	if r := run("", "review", "lead", "add-x", "--json"); r.code != 0 || strings.Contains(r.out, "docs_to_check") {
		t.Fatalf("%+v", r)
	}
}

func TestTodoDoneNamesTheDocumentsThisWorkLeftUnchecked(t *testing.T) {
	p, _, commit := workedOn(t)
	commit("", map[string]string{"src/a.go": "2\n"}) // uncommitted
	if r := run("", "todo", "accept", todoFor(t, p)); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("accept: %+v", r)
	}
	if r := run("", "todo", "done", todoFor(t, p), "보고"); r.code != 0 || !strings.Contains(docsLine(r.out), "docs/guide.md#Run") {
		t.Fatalf("done: %+v", r)
	}
	if r := run("", "todo", "done", todoFor(t, p), "보고", "--json"); r.code != 0 || !strings.Contains(r.out, `"docs_to_check"`) {
		t.Fatalf("done --json: %+v", r)
	}
	// The table of this checkout counts: a wrong one says nothing here (doctor names it).
	toml := filepath.Join(p.Root, ".worktrees", "work", project.ConfigName)
	if err := os.WriteFile(toml, []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := run("", "todo", "done", todoFor(t, p), "보고"); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("broken table: %+v", r)
	}
}

// In the main checkout with no remote there is no telling what this work is.
func TestDocumentsAreNotNamedWithoutABase(t *testing.T) {
	p, _, _ := workedOn(t)
	t.Chdir(p.Root)
	if err := os.WriteFile(filepath.Join(p.Root, "src/a.go"), []byte("2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if r := run("", "todo", "done", todoFor(t, p), "보고"); r.code != 0 || docsLine(r.out) != "" {
		t.Fatalf("no base: %+v", r)
	}
	gitRun(t, p.Root, "update-ref", "refs/remotes/origin/trunk", "HEAD")
	gitRun(t, p.Root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/trunk")
	if r := run("", "todo", "done", todoFor(t, p), "보고"); r.code != 0 || !strings.Contains(docsLine(r.out), "README.md") || strings.Contains(docsLine(r.out), "lib.md") {
		t.Fatalf("the remote's default branch is the base: %+v", r)
	}
}

// A role's worktree is where its change edits the documents, so doctor compares there.
func TestDoctorComparesDocumentsInTheCallersWorktree(t *testing.T) {
	p, work, commit := workedOn(t)
	commit("code", map[string]string{"src/a.go": "2\n"})
	detail := func() string {
		t.Helper()
		for _, c := range Diagnose(p, false) {
			if c.Component == "docs.stale" {
				data, _ := json.Marshal(c)
				return string(data)
			}
		}
		t.Fatal("no docs.stale")
		return ""
	}
	if got := detail(); !strings.Contains(got, "docs/guide.md#Run") || !strings.Contains(got, filepath.Base(work)) {
		t.Fatalf("worktree: %s", got)
	}
	t.Chdir(p.Root)
	if got := detail(); strings.Contains(got, "docs/guide.md#Run") || !strings.Contains(got, "docs/lib.md") {
		t.Fatalf("main checkout: %s", got)
	}
}
