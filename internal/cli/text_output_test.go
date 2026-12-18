package cli

import (
	"strings"
	"testing"
)

// Message commands print text an agent can read as it is; --json keeps the full record.
// 시나리오: 텍스트가 기본이다 / --json은 전체 기록이다
func TestMessageCommandsPrintTextByDefault(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	asRole(t, p, "lead")
	sent := run("", "send", "dev", "change: x\n상태: 수락", "--kind", "todo", "--thread", "change/x")
	if sent.code != 0 || strings.HasPrefix(strings.TrimSpace(sent.out), "{") ||
		!strings.Contains(sent.out, "sent ") || !strings.Contains(sent.out, "to dev") ||
		!strings.Contains(sent.out, "thread change/x") || !strings.Contains(sent.out, "kind todo") {
		t.Fatalf("send: %+v", sent)
	}

	asRole(t, p, "dev")
	peek := run("", "inbox", "--peek")
	if peek.code != 0 || strings.HasPrefix(strings.TrimSpace(peek.out), "[") || !strings.Contains(peek.out, "from lead") ||
		!strings.Contains(peek.out, "todo") || !strings.Contains(peek.out, "change/x") || !strings.Contains(peek.out, "1 new message") {
		t.Fatalf("peek: %+v", peek)
	}
	id := strings.Fields(peek.out)[0]

	got := run("", "inbox", id)
	if got.code != 0 || !strings.Contains(got.out, "== message "+id) || !strings.Contains(got.out, "from: lead") ||
		!strings.Contains(got.out, "kind: todo") || !strings.Contains(got.out, "\nchange: x\n상태: 수락\n") {
		t.Fatalf("inbox ID: %+v", got)
	}
	repeat := run("", "inbox", id)
	if repeat.code != 0 || !strings.Contains(repeat.out, "already received") || strings.Contains(repeat.out, "상태: 수락") ||
		!strings.Contains(repeat.out, "orai inbox "+id+" --again") {
		t.Fatalf("repeat: %+v", repeat)
	}

	replied := run("", "reply", id, "change: x\n상태: 완료")
	if replied.code != 0 || !strings.Contains(replied.out, "replied ") || !strings.Contains(replied.out, "to lead") ||
		!strings.Contains(replied.out, "kind status") {
		t.Fatalf("reply: %+v", replied)
	}

	asRole(t, p, "lead")
	drained := run("", "inbox", "--all")
	if drained.code != 0 || !strings.Contains(drained.out, "상태: 완료") || !strings.Contains(drained.out, "received 1 message") {
		t.Fatalf("inbox: %+v", drained)
	}
	if empty := run("", "inbox"); empty.code != 0 || !strings.Contains(empty.out, "no new messages") {
		t.Fatalf("empty inbox: %+v", empty)
	}
	if empty := run("", "inbox", "--peek"); empty.code != 0 || !strings.Contains(empty.out, "no new messages") {
		t.Fatalf("empty peek: %+v", empty)
	}
	if full := run("", "send", "dev", "x", "--json"); full.code != 0 || !strings.HasPrefix(strings.TrimSpace(full.out), "{") {
		t.Fatalf("send --json: %+v", full)
	}
}

// A full batch says more may be waiting, so an agent drains again.
func TestTextInboxSaysWhenMoreMayBeWaiting(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	asRole(t, p, "lead")
	run("", "send", "dev", "one")
	run("", "send", "dev", "two")
	asRole(t, p, "dev")
	if r := run("", "inbox", "--all", "--limit", "1"); r.code != 0 || !strings.Contains(r.out, "more may be waiting") {
		t.Fatalf("limited inbox: %+v", r)
	}
}

func TestStatusOfOneRoleHonorsJSON(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	if r := run("", "status", "dev", "--project", p.Root, "--json"); r.code != 0 || !strings.HasPrefix(strings.TrimSpace(r.out), "[") ||
		!strings.Contains(r.out, `"role": "dev"`) || strings.Contains(r.out, `"role": "lead"`) {
		t.Fatalf("status dev --json: %+v", r)
	}
}

// 시나리오: 토큰을 붙여 보낸다
func TestSendWarnsOfASecretOnStderr(t *testing.T) {
	clearEnv(t)
	p := newProject(t, t.TempDir())
	asRole(t, p, "dev")
	token := "gh" + "p_" + strings.Repeat("a1B2", 9)
	r := run("", "send", "lead", "로그\n\nGH="+token)
	if r.code != 0 || !strings.Contains(r.errOut, "github token (line 3)") || strings.Contains(r.errOut+r.out, token) {
		t.Fatalf("%+v", r)
	}
	if quiet := run("", "send", "lead", "GITHUB_TOKEN=$GITHUB_TOKEN"); quiet.code != 0 || quiet.errOut != "" {
		t.Fatalf("%+v", quiet)
	}
}
