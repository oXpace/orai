package cli

import (
	"strings"
	"testing"
)

// Issue #192: a target needs no Git worktree and no change; wrong options send nothing.
func TestReviewOfATarget(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	t.Chdir(p.Root)
	asRole(t, p, "dev")
	before := tree(t, p.MailRoot())
	for _, argv := range [][]string{
		{"review", "lead", "add-x", "--commit", ""},
		{"review", "lead", "add-x", "--target", "", "--revision", "2"},
		{"review", "lead", "add-x", "--revision", "2"},
		{"review", "lead", "--name", "plan"},
		{"review", "lead", "add-x", "본문", "--name", "plan", "--target", "x"},
		{"review", "approve", "x", "--target", "x"},
	} {
		if r := run("", argv...); r.code != 2 {
			t.Errorf("%v: %+v", argv, r)
		}
	}
	if tree(t, p.MailRoot()) != before {
		t.Fatal("a refused review sent something")
	}
	if r := run("", "review", "lead", "--name", "plan", "--target", "https://example.com/7", "--revision", "v2", "봐 주세요"); r.code != 0 ||
		!strings.Contains(r.out, "thread review/plan") {
		t.Fatalf("review: %+v", r)
	}
	asRole(t, p, "lead")
	if r := run("", "inbox", "--all"); !strings.Contains(r.out, "review: plan target: https://example.com/7 rev: v2") || !strings.Contains(r.out, "봐 주세요") ||
		!strings.Contains(r.out, "orai review approve") {
		t.Fatalf("received: %+v", r)
	}
}
