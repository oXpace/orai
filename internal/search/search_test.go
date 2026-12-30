package search

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/shelf"
)

func write(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

// newProject is a project whose orai.toml ends with extra, and a PATH without any tool.
func newProject(t *testing.T, extra string) *project.Project {
	t.Helper()
	t.Setenv("PATH", t.TempDir())
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, project.ConfigName), "schema = 2\nsession = \"t\"\n"+extra, 0o644)
	write(t, filepath.Join(root, "docs/restore.md"), "# 복원 절차\n\n백업에서 복원한다.\n", 0o644)
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func only(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

func text(r Result) string {
	var b bytes.Buffer
	Render(&b, r, project.Next{})
	return b.String()
}

const builtin = "[integrations.shelf]\nengine = \"builtin\"\ncollections = { docs = \"docs\" }\n"

// What is not set up is passed over quietly, and is a failure only when asked for.
func TestSourcesThatAreNotSetUp(t *testing.T) {
	p := newProject(t, "")
	r := Run(p, Options{Query: "복원", Limit: 5, Cwd: p.Root})
	if len(r.Sources) != 3 || r.Problem() {
		t.Fatalf("unasked: %+v", r)
	}
	for i, s := range r.Sources {
		if s.Name != Sources[i] || s.State != "skipped" {
			t.Errorf("source %d: %+v", i, s)
		}
	}
	if out := text(r); !strings.Contains(out, "mail: not searched (outside a role session no mailbox is read; add --as user") ||
		!strings.Contains(out, "does not show the thing is absent") {
		t.Errorf("text %q", out)
	}
	for _, name := range Sources {
		r := Run(p, Options{Query: "복원", Limit: 5, Cwd: p.Root, Sources: only(name)})
		if len(r.Sources) != 1 || r.Sources[0].State != "failed" || !r.Problem() || !strings.Contains(text(r), name+": FAILED — ") {
			t.Errorf("asked for %s: %+v", name, r)
		}
	}
}

func TestBuiltInDocuments(t *testing.T) {
	p := newProject(t, builtin)
	r := Run(p, Options{Query: "복원", Limit: 5, Sources: only("docs")})
	if r.Problem() || r.Sources[0].Detail != shelf.BuiltIn || len(r.Docs) != 1 || r.Docs[0].Path != "docs/restore.md" {
		t.Fatalf("%+v", r)
	}
	if out := text(r); !strings.Contains(out, "1 hit(s)") || !strings.Contains(out, "[docs] docs/restore.md:") || !strings.Contains(out, "open: orai read docs/restore.md:") {
		t.Errorf("text %q", out)
	}

	r = Run(p, Options{Query: "zebra", Limit: 5, Sources: only("docs")})
	notes := strings.Join(r.Sources[0].Notes, "\n")
	if r.Problem() || len(r.Docs) != 0 || !strings.Contains(notes, "nothing matched; no document contains zebra") || !strings.Contains(notes, "--also") {
		t.Fatalf("no match: %+v", r)
	}

	if err := os.RemoveAll(filepath.Join(p.Root, "docs")); err != nil {
		t.Fatal(err)
	}
	r = Run(p, Options{Query: "복원", Limit: 5, Sources: only("docs")})
	if notes := strings.Join(r.Sources[0].Notes, "\n"); !strings.Contains(notes, "orai doctor") {
		t.Fatalf("missing folder: %+v", r)
	}
}

// QMD that cannot answer: the files are scanned, and the exit status says so.
func TestDocumentsFallBackToAKeywordScan(t *testing.T) {
	p := newProject(t, strings.Replace(builtin, "builtin", "qmd", 1))
	r := Run(p, Options{Query: "복원", Limit: 5, Sources: only("docs")})
	if s := r.Sources[0]; s.State != "fallback" || s.Fix != "orai shelf init" || !r.Problem() || len(r.Docs) != 1 {
		t.Fatalf("%+v", r)
	}
	if out := text(r); !strings.Contains(out, "the shelf could not answer: the shelf has not been built") {
		t.Errorf("text %q", out)
	}
}

func TestMailbox(t *testing.T) {
	p := newProject(t, "")
	root := mail.Root(filepath.Join(t.TempDir(), "mail"))
	if err := mail.Init(root, []string{"dev", "lead"}); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Send("dev", []string{"lead"}, "복원 테스트를 했다", mail.SendOptions{Kind: "status", Thread: "t/sent"}); err != nil {
		t.Fatal(err)
	}
	if _, err := root.Send("lead", []string{"dev"}, "복원 비공개 본문", mail.SendOptions{Kind: "status", Thread: "t/new"}); err != nil {
		t.Fatal(err)
	}
	r := Run(p, Options{Query: "복원", Limit: 5, Sources: only("mail"), Mailbox: &Mailbox{Root: root, Me: "dev"}})
	out := text(r)
	if r.Problem() || len(r.Mail) != 1 || r.Pending != 1 || !strings.Contains(out, "dev → lead") || !strings.Contains(out, "1 message(s) not received yet") {
		t.Fatalf("%+v\n%s", r, out)
	}
	if strings.Contains(out, "비공개") {
		t.Errorf("shows the body of a message not received: %q", out)
	}
	b, err := json.Marshal(r)
	if err != nil || !strings.Contains(string(b), `"pending_mail":1`) || strings.Contains(string(b), "비공개") {
		t.Errorf("json %s %v", b, err)
	}
}

func TestCode(t *testing.T) {
	p := newProject(t, "[integrations.codegraph]\n")
	ask := func() Result {
		return Run(p, Options{Query: "Restore", Limit: 5, Cwd: p.Root, Sources: only("code")})
	}
	if r := ask(); r.Sources[0].Reason != "CodeGraph is not installed" || !r.Problem() {
		t.Fatalf("not installed: %+v", r)
	}
	fake := func(query string) {
		write(t, filepath.Join(os.Getenv("PATH"), "codegraph"), `#!/bin/sh
case "$1" in
status) echo '{"pendingChanges":{"added":1,"modified":2,"removed":0}}' ;;
query) `+query+` ;;
esac
`, 0o755)
	}
	fake(`printf '%s' '[{"node":{"name":"Restore","kind":"function","filePath":"a.go","startLine":3,"endLine":9,"signature":"(root string)","docstring":"Restore undoes\na run."},"score":1}]'`)
	if r := ask(); r.Sources[0].Fix != "orai code init" {
		t.Fatalf("no graph: %+v", r)
	}
	write(t, filepath.Join(p.Root, ".codegraph/codegraph.db"), "", 0o644)
	r := ask()
	out := text(r)
	for _, want := range []string{"symbols (codegraph .) · 1 hit(s)", "3 file(s) changed", "[code] function Restore  a.go:3-9", "Restore(root string)", "Restore undoes a run.", "orai read a.go:3-9"} {
		if !strings.Contains(out, want) {
			t.Errorf("no %q in %q", want, out)
		}
	}
	fake("exit 3")
	if r := ask(); r.Sources[0].State != "failed" || !strings.Contains(r.Sources[0].Reason, "query failed") {
		t.Fatalf("failing query: %+v", r)
	}
}

func TestRenderDocuments(t *testing.T) {
	r := Result{Sources: []Source{{Name: "docs", State: "ok", Detail: "x"}}, Code: []codegraph.Hit{{Name: "F", Kind: "function", Path: "f.go", Line: 1, EndLine: 1}}}
	for _, path := range []string{"a.md", "b.md", "c.md", "d.md"} {
		r.Docs = append(r.Docs, shelf.Hit{Path: path, Title: "T", Score: 0.5, Context: "설계", Excerpt: "첫 줄\n\n둘째 줄"})
	}
	out := text(r)
	if strings.Count(out, "context: 설계") != 1 || strings.Count(out, "(same as above)") != 3 || !strings.Contains(out, "a.md  T  (score 0.50)") ||
		!strings.Contains(out, "  │ 첫 줄\n  │ 둘째 줄\n") {
		t.Errorf("hits %q", out)
	}
	// At most four commands, in the order shown.
	if !strings.HasSuffix(out, "open: orai read a.md · orai read b.md · orai read c.md · orai read d.md\n") {
		t.Errorf("open line %q", out)
	}
}

func TestRelativeAndFirst(t *testing.T) {
	p := &project.Project{Root: "/p"}
	for dir, want := range map[string]string{"/p": ".", "/p/wt/dev": "wt/dev", "/elsewhere": "/elsewhere"} {
		if got := relative(p, dir); got != want {
			t.Errorf("relative(%s) = %s", dir, got)
		}
	}
	if got := strings.Join(first([]string{"a", "b", "c"}, 2), ","); got != "a,b,…" {
		t.Errorf("first: %s", got)
	}
}
