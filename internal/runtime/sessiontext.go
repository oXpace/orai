package runtime

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/work"
)

// Kickoff is the prompt a role session starts with: who it is, the inbox at a glance,
// and the one instruction to follow the Orai skill's "세션 시작" section. The commands
// and their options live in the skill, not here (#118, user 2026-12-13). `$orai` names
// the skill explicitly: Codex loads a mentioned skill's body, and Claude is pointed at it.
//
// A new conversation also gets the project folder (the one absolute path) and the role
// guide's path, which the skill cannot know.
func Kickoff(p *project.Project, role config.Role, resumed bool) string {
	if resumed {
		return sessionText(p, role, "Orai 역할 세션 재개", false)
	}
	return sessionText(p, role, "Orai 역할 세션", true)
}

// sessionText is a session's opening: the title, (for a new conversation) where things
// are, the inbox line, a drifted guide, and the pointer at the skill.
func sessionText(p *project.Project, role config.Role, title string, fresh bool) string {
	lines := []string{fmt.Sprintf("%s · %s · %s", title, role.Name, p.Name())}
	if fresh {
		where := "프로젝트 폴더 " + p.Root
		if role.Guide != "" {
			where += " · 역할 지침 " + role.Guide
		}
		lines = append(lines, where, roleFacts(p, role))
	}
	lines = append(lines, inboxLine(p, role.Name, fresh))
	if note := guideNote(p, role); note != "" {
		lines = append(lines, note)
	}
	lines = append(lines, "`$orai` 스킬의 \"세션 시작\"을 따른다.")
	return strings.Join(lines, "\n") + "\n"
}

// roleFacts is what a role must know about the project's roles; Orai writes it here
// instead of into role guides, which are the project's (2026-12-13 decision A).
func roleFacts(p *project.Project, role config.Role) string {
	line := "역할 " + role.Name + "(" + role.Provider + ")"
	var others []string
	for _, name := range p.Config.RoleNames() {
		if name != role.Name {
			others = append(others, name+"("+p.Config.Roles[name].Provider+")")
		}
	}
	if len(others) > 0 {
		line += " · 다른 역할 " + strings.Join(others, ", ")
	}
	if p.Config.Leader != "" {
		line += " · 리더 " + p.Config.Leader + " (정하기 어려운 것은 `decision`)"
	}
	return line
}

// inboxLine is the role's inbox at a glance: unread messages, owed requests (and how
// many are past the requester's deadline), open handoffs (a new conversation only). It
// never receives anything; a count it cannot tell is said, not read as none.
func inboxLine(p *project.Project, role string, handoffs bool) string {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return "받은편지함: 아직 없음"
	}
	var parts []string
	if ids, err := root.Pending(role); err != nil {
		parts = append(parts, "새 메시지 확인 못 함")
	} else if len(ids) > 0 {
		parts = append(parts, fmt.Sprintf("새 메시지 %d", len(ids)))
	}
	if owed, late, err := owedCount(p, role); err != nil {
		parts = append(parts, "답할 요청 확인 못 함")
	} else if owed > 0 {
		part := fmt.Sprintf("답할 요청 %d", owed)
		if late > 0 {
			part += fmt.Sprintf(" (시한 지남 %d)", late)
		}
		parts = append(parts, part)
	}
	if handoffs {
		if open, err := work.OpenHandoffs(root, role); err != nil {
			parts = append(parts, "인계 확인 못 함")
		} else if len(open) > 0 {
			parts = append(parts, fmt.Sprintf("인계 %d", len(open)))
		}
	}
	if len(parts) == 0 {
		return "받은편지함: 비어 있음"
	}
	return "받은편지함: " + strings.Join(parts, " · ")
}

// GuidanceStale reports whether the generated guidance (AGENTS.md block, skill, role
// guide blocks) differs from what this Orai writes. A variable for tests.
var GuidanceStale = func(p *project.Project) bool {
	return scaffold.Diagnose(p.Root).Status != doctor.Healthy
}

func staleGuidance(p *project.Project) string {
	return "지침이 이 Orai 버전과 다름 → " + p.Next.Command("orai setup") + " (생성한 부분만 고친다)"
}

// RecoveryContext is what the SessionStart hook adds after a compaction, which dropped
// most of the conversation: who the role is, where, and the inbox at a glance. A start
// or resume adds nothing: the prompt carries it (sourceContext).
func RecoveryContext(p *project.Project, role config.Role) string {
	where := "프로젝트 폴더 " + p.Root
	if role.Guide != "" {
		where += " · 역할 지침 " + role.Guide
	}
	lines := []string{fmt.Sprintf("Orai 역할 세션 · %s · %s", role.Name, p.Name()), where, inboxLine(p, role.Name, false)}
	if note := guideNote(p, role); note != "" {
		lines = append(lines, note)
	}
	return strings.Join(lines, "\n") + "\n"
}

// sourceContext is the SessionStart context for a hook source: none for startup and
// resume (the prompt Orai started the session with carries it), the recovery context
// after compact, a new conversation's after clear.
func sourceContext(p *project.Project, role config.Role, source string) string {
	switch source {
	case "compact":
		return RecoveryContext(p, role)
	case "clear":
		return ClearContext(p, role)
	}
	return ""
}

// owedCount counts the requests the role received and has not closed (orai inbox
// --open's judgment, this computer's marks included) and how many of them are past the
// requester's follow-up deadline (AMQ's owed clock, #2077, #2338). It receives nothing.
func owedCount(p *project.Project, role string) (owed, late int, err error) {
	root := mail.Root(p.MailRoot())
	closed, err := ClosedRequests(p, role)
	if err != nil {
		return 0, 0, err
	}
	open, err := work.Open(root, role, false, work.Marks{Closed: closed})
	if err != nil {
		return 0, 0, err
	}
	now, deadlines := Now(), work.NewDeadlines(root)
	for _, r := range open {
		if due, ok := deadlines.Of(r.With, r.ID); ok && now.After(due) {
			late++
		}
	}
	return len(open), late, nil
}

// ClosedRequests are the received requests handle marked handled on this computer
// (`orai inbox --close`).
func ClosedRequests(p *project.Project, handle string) (map[string]bool, error) {
	return work.LoadClosed(filepath.Join(p.StateDir(), "open-requests", handle+".json"))
}

// ClearContext is the context after /clear, which dropped the whole conversation: what a
// new conversation gets.
func ClearContext(p *project.Project, role config.Role) string {
	return sessionText(p, role, "Orai 역할 세션 (clear 뒤)", true)
}
