package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

// SettledThrough is AMQ's label for a requester's marker that closes its older requests
// to one recipient on one thread (internal/thread/obligation.go).
const SettledThrough = "settled-through"

// Settled is the state of a request its requester settled with a marker.
const Settled = "정리됨"

// FormatAge writes how long a request has waited: minutes under an hour, hours under a
// day, days after that.
func FormatAge(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%d분", max(1, int(d.Minutes())))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d시간", int(d.Hours()))
	}
	return fmt.Sprintf("%d일", int(d.Hours()/24))
}

// settledThrough maps a (requester, recipient, thread) to the newest request ID the
// requester settled for that recipient: every request of the pair on the thread with an
// ID up to it is closed. markers are messages labelled settled-through.
func settledThrough(markers []mail.Message) map[string]string {
	through := map[string]string{}
	for _, m := range markers {
		h := m.Header
		if !contains(h.Labels, SettledThrough) || len(h.Refs) == 0 {
			continue
		}
		anchor := h.Refs[len(h.Refs)-1]
		for _, to := range h.To {
			key := pairKey(h.From, to, h.Thread)
			if anchor > through[key] {
				through[key] = anchor
			}
		}
	}
	return through
}

// supersessions maps a request replaced with `orai inbox --settle --superseded-by` to its
// successor. The marker names only the replaced request; older ones it covers are settled.
func supersessions(markers []mail.Message) map[string]string {
	next := map[string]string{}
	for _, m := range markers {
		h := m.Header
		if by, _ := h.Context[SupersededByKey].(string); by != "" && contains(h.Labels, SettledThrough) && len(h.Refs) > 0 {
			next[h.Refs[len(h.Refs)-1]] = by
		}
	}
	return next
}

func pairKey(requester, recipient, thread string) string {
	return requester + "\x00" + recipient + "\x00" + thread
}

// isSettled reports whether request id from requester to recipient on thread is settled.
func isSettled(through map[string]string, requester, recipient, thread, id string) bool {
	anchor, ok := through[pairKey(requester, recipient, thread)]
	return ok && id <= anchor // IDs start with the UTC time
}

// SettleGroup is the open requests me sent to one recipient on one thread before a
// bound: one marker settles them all, through Anchor (the newest of them).
type SettleGroup struct {
	To     string   `json:"to"`
	Thread string   `json:"thread"`
	Anchor string   `json:"anchor"`
	IDs    []string `json:"ids"`
}

// SettlePlan groups the open requests me sent before `before` by (thread, recipient),
// counting only the recipients that have not closed them. to and thread narrow it.
func SettlePlan(root mail.Root, me string, before time.Time, to, thread string, marks Marks) ([]SettleGroup, error) {
	plan, _, err := SettlePlanKept(root, me, before, to, thread, marks)
	return plan, err
}

// SettlePlanKept is SettlePlan that also returns the requests it left out because they
// carry a KeptLabels label.
func SettlePlanKept(root mail.Root, me string, before time.Time, to, thread string, marks Marks) ([]SettleGroup, []string, error) {
	open, err := Open(root, me, true, marks)
	if err != nil {
		return nil, nil, err
	}
	var kept []string
	groups := map[string]*SettleGroup{}
	for _, r := range open {
		created, err := time.Parse(time.RFC3339Nano, r.Created)
		if err != nil || !created.Before(before) || (thread != "" && r.Thread != thread) {
			continue
		}
		if Kept(r.Labels) {
			kept = append(kept, r.ID)
			continue
		}
		for _, rc := range r.Recipients {
			if rc.Closed || rc.Status == Undelivered || (to != "" && rc.Name != to) {
				continue
			}
			key := pairKey(me, rc.Name, r.Thread)
			g := groups[key]
			if g == nil {
				g = &SettleGroup{To: rc.Name, Thread: r.Thread}
				groups[key] = g
			}
			g.IDs = append(g.IDs, r.ID)
			if r.ID > g.Anchor {
				g.Anchor = r.ID
			}
		}
	}
	plan := []SettleGroup{}
	for _, g := range groups {
		sort.Strings(g.IDs)
		plan = append(plan, *g)
	}
	sort.Slice(plan, func(i, j int) bool {
		if plan[i].To != plan[j].To {
			return plan[i].To < plan[j].To
		}
		return plan[i].Thread < plan[j].Thread
	})
	return plan, kept, nil
}

// Settle sends the group's marker: a passive decision labelled settled-through that
// refers to the anchor, so both sides close the group's requests.
func Settle(root mail.Root, me string, g SettleGroup) (mail.SendResult, error) {
	body := fmt.Sprintf("%s: %s\n\n이 thread에서 %s까지 보낸 요청 %d건을 정리했다. 답하지 않아도 된다.\n", SettledThrough, g.Anchor, mail.ShortID(g.Anchor), len(g.IDs))
	return root.Send(me, []string{g.To}, body, mail.SendOptions{Kind: "decision", Thread: g.Thread, Refs: []string{g.Anchor},
		Labels: []string{SettledThrough}, Notify: mail.NotifyPassive, Subject: SettledThrough + " " + mail.ShortID(g.Anchor)})
}

// Timer is a follow-up timer in AMQ's format (internal/followup, schema 1): written once
// in the sender's follow-ups/ when a request is sent, removed when it is promoted.
type Timer struct {
	Schema      int       `json:"schema"`
	RequestID   string    `json:"request_id"`
	To          string    `json:"to"`
	Thread      string    `json:"thread"`
	Subject     string    `json:"subject,omitempty"`
	RequestKind string    `json:"request_kind,omitempty"`
	Sent        time.Time `json:"sent"`
	Due         time.Time `json:"due"`
	NoticeID    string    `json:"notice_id"`
	Notify      string    `json:"notify,omitempty"`
}

// FollowUpDue is when the requester from expects an answer to its request id: the due
// time of the follow-up timer it set with --follow-up (false: none, or unreadable).
func FollowUpDue(root mail.Root, from, id string) (time.Time, bool) {
	data, err := os.ReadFile(filepath.Join(followUpDir(root, from), id+".json"))
	if err != nil {
		return time.Time{}, false
	}
	var timer Timer
	if json.Unmarshal(data, &timer) != nil || timer.Due.IsZero() {
		return time.Time{}, false
	}
	return timer.Due, true
}

// Deadlines answers when requesters expect their answers, reading each requester's
// inbox at most once and only when a timer is gone.
type Deadlines struct {
	root    mail.Root
	notices map[string]map[string]time.Time // requester → request ID → due
}

func NewDeadlines(root mail.Root) *Deadlines {
	return &Deadlines{root: root, notices: map[string]map[string]time.Time{}}
}

// Of is when from expects an answer to its request id: its follow-up timer, or, once
// the timer became a notice (PromoteFollowUps removes it), that notice.
func (d *Deadlines) Of(from, id string) (time.Time, bool) {
	if due, ok := FollowUpDue(d.root, from, id); ok {
		return due, true
	}
	if _, read := d.notices[from]; !read {
		received, _, err := d.root.Mailbox(from)
		if err != nil {
			received = nil // no deadline known, as with an unreadable timer
		}
		d.Add(from, received)
	}
	due, ok := d.notices[from][id]
	return due, ok
}

// Add takes the follow-up notices from what requester received, already read.
func (d *Deadlines) Add(requester string, received []mail.Message) {
	due := map[string]time.Time{}
	for _, m := range received {
		h := m.Header
		if h.From != requester || !contains(h.Labels, FollowUpLabel) {
			continue
		}
		if at, err := time.Parse(time.RFC3339Nano, h.Created); err == nil {
			for _, id := range h.Refs {
				due[id] = at
			}
		}
	}
	d.notices[requester] = due
}

// FollowUpLabel marks a follow-up notice (AMQ's label).
const FollowUpLabel = "follow-up"

func followUpDir(root mail.Root, me string) string { return root.Path("agents", me, "follow-ups") }

// ArmFollowUp writes the timer of a request just sent to one recipient, due after the
// given time.
func ArmFollowUp(root mail.Root, me string, sent mail.SendResult, kind string, after time.Duration) error {
	if len(sent.To) != 1 {
		return usagef("--follow-up needs exactly one recipient (got %d)", len(sent.To))
	}
	at := time.Now().UTC()
	if id, err := time.Parse("2006-01-02T15-04-05.000Z", strings.SplitN(sent.ID, "_", 2)[0]); err == nil {
		at = id
	}
	due := at.Add(after)
	timer := Timer{Schema: 1, RequestID: sent.ID, To: sent.To[0], Thread: sent.Thread, Subject: sent.Subject,
		RequestKind: kind, Sent: at, Due: due, NoticeID: mail.IDAt(due)}
	data, err := json.MarshalIndent(timer, "", "  ")
	if err != nil {
		return err
	}
	dir := followUpDir(root, me)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return state.AtomicWrite(filepath.Join(dir, sent.ID+".json"), append(data, '\n'), 0o600)
}

// PromoteFollowUps handles me's timers that are due at now: a request still open gets a
// notice in me's inbox (once: the notice ID is fixed), a closed one only loses its timer.
// It reads the mailbox only when a timer is due, and returns how many notices it
// delivered.
func PromoteFollowUps(root mail.Root, me string, now time.Time) (int, error) {
	dir := followUpDir(root, me)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	var due []Timer
	var paths []string
	for _, e := range entries {
		if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var t Timer
		if json.Unmarshal(data, &t) != nil || t.Schema != 1 || t.RequestID == "" || t.NoticeID == "" {
			continue // AMQ quarantines it; left for the operator
		}
		if !t.Due.After(now) {
			due, paths = append(due, t), append(paths, path)
		}
	}
	if len(due) == 0 {
		return 0, nil
	}
	open, err := Open(root, me, true, Marks{})
	if err != nil {
		return 0, err
	}
	still := map[string]bool{}
	for _, r := range open {
		still[r.ID] = true
	}
	delivered := 0
	var errs []error
	for i, t := range due {
		if still[t.RequestID] {
			ok, err := root.DeliverOnce(me, notice(t, me))
			if err != nil {
				errs = append(errs, fmt.Errorf("follow-up %s: %w", t.RequestID, err))
				continue // keep the timer for the next pass
			}
			if ok {
				delivered++
			}
		}
		if err := os.Remove(paths[i]); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return delivered, errors.Join(errs...)
}

// notice is the reminder for an open request at its follow-up time (AMQ's header).
func notice(t Timer, me string) mail.Message {
	subject := "Still open with " + t.To
	if t.Subject != "" {
		subject += ": " + t.Subject
	}
	body := fmt.Sprintf("시한까지 닫히지 않은 요청: %s (%s에게 %s 보냄)\n\norai inbox --open --sent\n", mail.ShortID(t.RequestID), t.To, FormatAge(t.Due.Sub(t.Sent))+" 전")
	return mail.Message{Header: mail.Header{
		Schema: 1, ID: t.NoticeID, From: me, To: []string{me}, Thread: t.Thread, Subject: subject,
		Created: t.Due.UTC().Format(time.RFC3339Nano), Refs: []string{t.RequestID}, Priority: "normal", Kind: "status",
		Labels: []string{FollowUpLabel}, Notify: t.Notify,
		Context: map[string]any{"follow_up": map[string]any{"request_id": t.RequestID, "to": t.To,
			"sent": t.Sent.UTC().Format(time.RFC3339Nano), "due": t.Due.UTC().Format(time.RFC3339Nano)}},
	}, Body: body}
}
