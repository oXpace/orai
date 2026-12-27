package work

import (
	"fmt"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/mail"
)

// HandoffClosedLabel ends a work's handoff: its notes are no longer offered.
const HandoffClosedLabel = "handoff-closed"

// MaxHandoff bounds a handoff note: a pointer to the work, not its record.
const MaxHandoff = 16 * 1024

// Handoff is the latest note on one work of a role.
type Handoff struct {
	ID      string `json:"id"`
	Work    string `json:"work"` // "" for the role's default handoff
	Thread  string `json:"thread"`
	Subject string `json:"subject"`
	Created string `json:"created"`
	Closed  bool   `json:"closed"`
	Body    string `json:"body,omitempty"`
}

// HandoffThread is the thread of role's handoff on work ("": its default one).
func HandoffThread(role, work string) string {
	if work == "" {
		return "handoff/" + role
	}
	return "handoff/" + role + "/" + work
}

// CheckWork validates a handoff work name.
func CheckWork(work string) error {
	if work != "" && !namePattern.MatchString(work) {
		return usagef("--work %q: use lowercase letters, digits and dashes", work)
	}
	return nil
}

// Handoffs lists the latest handoff note of each work of me, oldest work first. The
// notes are me's own messages to itself (received, so read).
func Handoffs(root mail.Root, me string) ([]Handoff, error) {
	received, _, err := root.Mailbox(me)
	if err != nil {
		return nil, err
	}
	return HandoffsIn(received, me), nil
}

// HandoffsIn is Handoffs of the messages me received.
func HandoffsIn(received []mail.Message, me string) []Handoff {
	prefix := HandoffThread(me, "")
	latest := map[string]mail.Message{}
	for _, m := range received {
		h := m.Header
		if h.From != me || !contains(h.Labels, HandoffLabel) || (h.Thread != prefix && !strings.HasPrefix(h.Thread, prefix+"/")) {
			continue
		}
		if prev, ok := latest[h.Thread]; !ok || h.ID > prev.Header.ID {
			latest[h.Thread] = m
		}
	}
	out := []Handoff{}
	for thread, m := range latest {
		h := m.Header
		out = append(out, Handoff{ID: h.ID, Work: strings.TrimPrefix(strings.TrimPrefix(thread, prefix), "/"), Thread: thread,
			Subject: h.Subject, Created: h.Created, Closed: contains(h.Labels, HandoffClosedLabel), Body: m.Body})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// OpenHandoffs is Handoffs without the ended ones.
func OpenHandoffs(root mail.Root, me string) ([]Handoff, error) {
	all, err := Handoffs(root, me)
	if err != nil {
		return nil, err
	}
	open := []Handoff{}
	for _, h := range all {
		if !h.Closed {
			open = append(open, h)
		}
	}
	return open, nil
}

// WriteHandoff files body as me's handoff note on work, replacing the previous one (refs).
func WriteHandoff(root mail.Root, me, work, body string) (mail.SendResult, error) {
	if err := CheckWork(work); err != nil {
		return mail.SendResult{}, err
	}
	if strings.TrimSpace(body) == "" {
		return mail.SendResult{}, usagef("a handoff needs a body: goal, done, left, decisions, blockers, next step")
	}
	if len(body) > MaxHandoff {
		return mail.SendResult{}, usagef("the handoff is %d bytes, over %d: keep it short and point at the records (PR, issue, message and job IDs) instead of copying them",
			len(body), MaxHandoff)
	}
	return writeNote(root, me, work, body, mail.FirstLine(body, 80), []string{HandoffLabel})
}

// CloseHandoff ends me's handoff on work with a closing note.
func CloseHandoff(root mail.Root, me, work, reason string) (mail.SendResult, error) {
	if err := CheckWork(work); err != nil {
		return mail.SendResult{}, err
	}
	all, err := Handoffs(root, me)
	if err != nil {
		return mail.SendResult{}, err
	}
	for _, h := range all {
		if h.Work == work && !h.Closed {
			if strings.TrimSpace(reason) == "" {
				reason = "인계를 끝냈다"
			}
			return writeNote(root, me, work, "handoff closed: "+reason+"\n", "끝남: "+mail.FirstLine(reason, 60),
				[]string{HandoffLabel, HandoffClosedLabel})
		}
	}
	return mail.SendResult{}, usagef("no open handoff%s to close", workSuffix(work))
}

func writeNote(root mail.Root, me, work, body, subject string, labels []string) (mail.SendResult, error) {
	all, err := Handoffs(root, me)
	if err != nil {
		return mail.SendResult{}, err
	}
	var refs []string
	for _, h := range all {
		if h.Work == work {
			refs = []string{h.ID}
		}
	}
	return root.Send(me, []string{me}, body, mail.SendOptions{Kind: "status", Thread: HandoffThread(me, work),
		Subject: subject, Refs: refs, Labels: labels})
}

func workSuffix(work string) string {
	if work == "" {
		return ""
	}
	return fmt.Sprintf(" for --work %s", work)
}
