package work

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/oXpace/orai/internal/mail"
)

// Trail is one message that bears on a request, header only (no body is shown).
type Trail struct {
	ID      string   `json:"id"`
	From    string   `json:"from"`
	To      []string `json:"to"`
	Kind    string   `json:"kind"`
	Created string   `json:"created"`
	Labels  []string `json:"labels,omitempty"`
	// State is the answer's state or verdict line (상태:, 판정:), if it has one.
	State string `json:"state,omitempty"`
	// SupersededBy and Reason come from a settle marker that replaced the request (AMQ
	// context superseded_by, settlement_reason); Reason is also a deviation's subject.
	SupersededBy string `json:"superseded_by,omitempty"`
	Reason       string `json:"reason,omitempty"`
}

// Explained is a request with what it was judged from: the messages whose refs name it
// (evidence) and, for reference only, the other messages on its thread after it
// (related). Being on the same thread does not make a message an answer.
type Explained struct {
	Request
	Evidence []Trail `json:"evidence"`
	Related  []Trail `json:"related"`
}

// Explain gathers the evidence of each request from me's own mailbox. It reads, and
// changes nothing.
func Explain(root mail.Root, me string, requests []Request) ([]Explained, error) {
	received, outgoing, err := root.Mailbox(me)
	if err != nil {
		return nil, err
	}
	all := append(append([]mail.Message{}, received...), outgoing...)
	sort.SliceStable(all, func(i, j int) bool { return all[i].Header.ID < all[j].Header.ID })
	out := make([]Explained, 0, len(requests))
	for _, r := range requests {
		e := Explained{Request: r, Evidence: []Trail{}, Related: []Trail{}}
		for _, m := range all {
			h := m.Header
			if h.ID == r.ID {
				continue
			}
			switch {
			case contains(h.Refs, r.ID):
				e.Evidence = append(e.Evidence, trail(m))
			case h.Thread == r.Thread && h.ID > r.ID:
				e.Related = append(e.Related, trail(m))
			}
		}
		out = append(out, e)
	}
	return out, nil
}

// DeviationLabel marks a recipient's status reply that says why it does not do what a
// request asked; the request stays open (AMQ #2062).
const DeviationLabel = "deviation"

func trail(m mail.Message) Trail {
	h := m.Header
	t := Trail{ID: h.ID, From: h.From, To: h.To, Kind: h.Kind, Created: h.Created, Labels: h.Labels}
	if state := lineAfterFirst(m.Body, stateLine); state != "" {
		t.State = state
	} else if verdict := lineAfterFirst(m.Body, verdictLine); verdict != "" {
		t.State = verdict
	}
	if contains(h.Labels, SettledThrough) {
		t.SupersededBy, _ = h.Context[SupersededByKey].(string)
		t.Reason, _ = h.Context[SettlementReasonKey].(string)
	}
	if contains(h.Labels, DeviationLabel) {
		t.Reason = h.Subject
	}
	return t
}

// Context keys of a settle marker that replaces a request (AMQ internal/thread).
const (
	SupersededByKey     = "superseded_by"
	SettlementReasonKey = "settlement_reason"
)

// maxReason is AMQ's limit on a settlement reason.
const maxReason = 1024

// Supersession is the marker Supersede sends: the old request, its successor, and the
// recipients that still have the old one open.
type Supersession struct {
	Old    string   `json:"old"`
	New    string   `json:"new"`
	Thread string   `json:"thread"`
	To     []string `json:"to"`
	Reason string   `json:"reason"`
}

// PlanSupersede checks that me can replace its open request oldID with its newer request
// newID and returns the marker to send. It refuses when the marker would also settle
// another open request (settled-through closes everything up to the ID on the thread).
func PlanSupersede(root mail.Root, me, oldID, newID, reason string, marks Marks) (Supersession, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || len(reason) > maxReason || !utf8.ValidString(reason) {
		return Supersession{}, usagef("--reason must say why, in at most %d bytes", maxReason)
	}
	_, outgoing, err := root.Mailbox(me)
	if err != nil {
		return Supersession{}, err
	}
	sentByID := map[string]mail.Header{}
	for _, m := range outgoing {
		sentByID[m.Header.ID] = m.Header
	}
	newer, ok := sentByID[newID]
	if !ok || !IsRequest(newer) {
		return Supersession{}, usagef("--superseded-by must name a request you sent (question, request for a decision, todo or review request)")
	}
	if newID <= oldID {
		return Supersession{}, usagef("--superseded-by must name a request sent after %s", mail.ShortID(oldID))
	}
	open, err := Open(root, me, true, marks)
	if err != nil {
		return Supersession{}, err
	}
	var old *Request
	for i := range open {
		if open[i].ID == oldID {
			old = &open[i]
		}
	}
	if old == nil {
		return Supersession{}, usagef("%s is not an open request you sent", mail.ShortID(oldID))
	}
	s := Supersession{Old: oldID, New: newID, Thread: old.Thread, Reason: reason}
	for _, rc := range old.Recipients {
		if !rc.Closed && rc.Status != Undelivered {
			s.To = append(s.To, rc.Name)
		}
	}
	if len(s.To) == 0 {
		return Supersession{}, usagef("%s has no recipient with it still open", mail.ShortID(oldID))
	}
	// This computer's --close marks do not close a request for its recipients, and the
	// marker would: look at what is open in the mail itself.
	unmarked, err := Open(root, me, true, Marks{Undelivered: marks.Undelivered})
	if err != nil {
		return Supersession{}, err
	}
	var also []string
	for _, r := range unmarked {
		if r.ID >= oldID || r.Thread != old.Thread || Kept(r.Labels) {
			continue
		}
		for _, rc := range r.Recipients {
			if !rc.Closed && contains(s.To, rc.Name) {
				also = append(also, mail.ShortID(r.ID))
				break
			}
		}
	}
	if len(also) > 0 {
		return Supersession{}, usagef("replacing %s would also close the earlier open request(s) %s on thread %s; settle or close those first",
			mail.ShortID(oldID), strings.Join(also, ", "), old.Thread)
	}
	return s, nil
}

// Supersede sends the marker: AMQ's settled-through decision with the successor and the
// reason in its context, passive, so the recipients are not woken.
func Supersede(root mail.Root, me string, s Supersession) (mail.SendResult, error) {
	body := fmt.Sprintf("%s: %s\n%s: %s\n\n이 요청(%s)은 %s로 대체됐다. 이유: %s\n옛 요청에는 답하지 않아도 된다.\n",
		SettledThrough, s.Old, SupersededByKey, s.New, mail.ShortID(s.Old), mail.ShortID(s.New), s.Reason)
	return root.Send(me, s.To, body, mail.SendOptions{Kind: "decision", Thread: s.Thread, Refs: []string{s.Old},
		Labels: []string{SettledThrough}, Notify: mail.NotifyPassive, Subject: "superseded-by " + mail.ShortID(s.New),
		Context: map[string]any{SupersededByKey: s.New, SettlementReasonKey: s.Reason}})
}

// CloseWith is the command that closes a request received as h, with the placeholders a
// role fills in (AMQ prints "Close with:" the same way); "" for a message that is not a
// request.
func CloseWith(h mail.Header, body string) string {
	if !IsRequest(h) {
		return ""
	}
	id := mail.ShortID(h.ID)
	switch h.Kind {
	case "question":
		return "orai reply " + id + " '<답>'"
	case "decision":
		return "orai reply " + id + " '<결정>'"
	case "todo":
		return "orai todo done " + id + " --file <보고> | orai todo reject " + id + " '<이유>'"
	case "review_request":
		if reviewLine.MatchString(firstLine(body)) {
			return "orai review approve " + id + " | orai review changes " + id + " '<고칠 것>'"
		}
		return "orai reply " + id + " '<판정>'"
	}
	return ""
}
