// Package work writes the formats of handing work over and reviewing it, so agents give
// only the content: kind, thread, first line and the state or verdict line come from
// here. Messages stay AMQ schema 1 with the existing kinds. Of another role's mailbox it
// reads only a requester's deadlines (Deadlines): follow-up timers and notices.
package work

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/state"
)

// UsageError is a mistake in what was asked; nothing was sent.
type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

func usagef(format string, args ...any) error { return &UsageError{fmt.Sprintf(format, args...)} }

// Answers to a todo and their state lines (0.7.0 contract: `상태: 수락|반려|막힘|완료`).
var States = map[string]string{"accept": "수락", "reject": "반려", "block": "막힘", "done": "완료"}

// Verdicts on a review request.
var Verdicts = map[string]string{"approve": "승인", "changes": "수정 요청"}

// needsReason lists the answers that are refused without a body.
var needsReason = map[string]bool{"reject": true, "block": true, "done": true, "changes": true}

// NeedsBody reports whether action is refused without a body.
func NeedsBody(action string) bool { return needsReason[action] }

const (
	stateLine   = "상태: "
	verdictLine = "판정: "
	// Pending is a todo nobody has answered yet.
	Pending = "대기"
)

var (
	// todoLine and reviewLine are the first lines the commands write; messages without
	// them (mail from before 0.8, free-form todos) are not tracked as open requests.
	todoLine      = regexp.MustCompile(`^(change: [a-z0-9][a-z0-9-]*( task: [0-9.]+)?|todo: [a-z0-9][a-z0-9-]*)$`)
	reviewLine    = regexp.MustCompile(`^(change: [a-z0-9][a-z0-9-]* commit: [0-9a-f]{7,64}|(change|review): [a-z0-9][a-z0-9-]* target: \S+( rev: \S+)?)$`)
	changePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	taskPattern   = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*$`)
	namePattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
)

// Ref is what a todo is about: a change (and optionally one task of it), or a short
// name for work without a change.
type Ref struct {
	Change, Task, Name string
}

// ParseRef reads `<change>` or `<change>:<task>`.
func ParseRef(text string) (Ref, error) {
	change, task, hasTask := strings.Cut(text, ":")
	if !changePattern.MatchString(change) || change == "archive" {
		return Ref{}, usagef("%q is not a change name (openspec/changes/<name>)", change)
	}
	if hasTask && !taskPattern.MatchString(task) {
		return Ref{}, usagef("%q is not a task number from tasks.md, such as 1.2", task)
	}
	return Ref{Change: change, Task: task}, nil
}

// NameRef is work without a change.
func NameRef(name string) (Ref, error) {
	if !namePattern.MatchString(name) {
		return Ref{}, usagef("--name takes a short name of lowercase letters, digits and -, got %q", name)
	}
	return Ref{Name: name}, nil
}

func (r Ref) Thread() string {
	if r.Name != "" {
		return "todo/" + r.Name
	}
	return "change/" + r.Change
}

func (r Ref) FirstLine() string {
	switch {
	case r.Name != "":
		return "todo: " + r.Name
	case r.Task != "":
		return "change: " + r.Change + " task: " + r.Task
	default:
		return "change: " + r.Change
	}
}

// CheckChange requires the change in the caller's worktree, where the recipient will
// read it from once it is committed.
func CheckChange(worktree, change string) error {
	info, err := os.Stat(filepath.Join(worktree, "openspec", "changes", change))
	if err != nil || !info.IsDir() {
		return usagef("no change %s in %s (openspec/changes/%s)", change, worktree, change)
	}
	return nil
}

// compose writes the first line, the state or verdict line, cited lines (job results)
// and the body.
func compose(first, line, body string, cites ...string) string {
	text := first + "\n"
	if line != "" {
		text += line + "\n"
	}
	for _, c := range cites {
		text += c + "\n"
	}
	if body = strings.TrimSpace(body); body != "" {
		text += "\n" + body + "\n"
	}
	return text
}

func firstLine(body string) string {
	line, _, _ := strings.Cut(strings.TrimLeft(body, "\n"), "\n")
	return strings.TrimSpace(line)
}

// lineAfterFirst returns the value of the second line when it starts with prefix.
func lineAfterFirst(body, prefix string) string {
	lines := strings.SplitN(strings.TrimLeft(body, "\n"), "\n", 3)
	if len(lines) < 2 || !strings.HasPrefix(lines[1], prefix) {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(lines[1], prefix))
}

// Assign sends one todo about ref to every recipient in to.
func Assign(root mail.Root, me string, to []string, ref Ref, body string) (mail.SendResult, error) {
	if ref.Name != "" && strings.TrimSpace(body) == "" {
		return mail.SendResult{}, usagef("a todo without a change needs its completion conditions as the body")
	}
	return root.Send(me, to, compose(ref.FirstLine(), "", body),
		mail.SendOptions{Kind: "todo", Thread: ref.Thread(), Subject: ref.FirstLine()})
}

func original(root mail.Root, me, id, kind, what string) (mail.Message, error) {
	msg, err := root.Original(me, id)
	if errors.Is(err, mail.ErrNotFound) {
		return mail.Message{}, usagef("no message %s in your inbox; answer only what you received", id)
	}
	if err != nil {
		return mail.Message{}, err
	}
	if msg.Header.Kind != kind {
		return mail.Message{}, usagef("message %s is a %s, not a %s; %s answers only those", id, orNone(msg.Header.Kind), kind, what)
	}
	return msg, nil
}

func orNone(kind string) string {
	if kind == "" {
		return "message without kind"
	}
	return kind
}

// Answer replies to a received todo with its first line and a state line.
func Answer(root mail.Root, me, id, action, body string, cites ...string) (mail.SendResult, error) {
	state, ok := States[action]
	if !ok {
		return mail.SendResult{}, usagef("unknown answer %q (accept, reject, block, done)", action)
	}
	if needsReason[action] && strings.TrimSpace(body) == "" {
		return mail.SendResult{}, usagef("`todo %s` needs a body: %s", action, map[string]string{
			"reject": "why it is refused", "block": "what is needed to continue", "done": "the report"}[action])
	}
	msg, err := original(root, me, id, "todo", "`orai todo "+action+"`")
	if err != nil {
		return mail.SendResult{}, err
	}
	// An acceptance asks nothing of the sender, so it waits for the sender's next turn
	// instead of starting one (notify: passive). Refusal, blockage and completion all
	// need the sender to act and wake as before.
	notify := ""
	if action == "accept" {
		notify = mail.NotifyPassive
	}
	return root.ReplyNotify(me, id, compose(firstLine(msg.Body), stateLine+state, body, cites...), "status", notify)
}

// Git reads the worktree without taking optional locks.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// Subject is what a review is of: a change at a commit (the worktree's HEAD unless
// Commit names another), or a target outside the worktree with, optionally, its revision.
// Only a target may go without a change, under a short name.
type Subject struct {
	Change, Name     string
	Commit           string
	Target, Revision string
}

func (s Subject) check() error {
	switch {
	case s.Commit != "" && s.Target != "":
		return usagef("--commit and --target name different things to review; give one")
	case s.Revision != "" && s.Target == "":
		return usagef("--revision is the revision of a --target")
	case s.Name != "" && s.Target == "":
		return usagef("--name is for a --target without a change; a commit is reviewed as a change")
	case strings.ContainsFunc(s.Target+s.Revision, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }):
		return usagef("--target and --revision take no spaces (write a space in a URL as %%20)")
	}
	return nil
}

// firstLine resolves the subject in worktree and writes the first line. What it names
// must exist as named: nothing falls back to HEAD.
func (s Subject) firstLine(worktree string) (string, error) {
	if s.Target != "" {
		first := "change: " + s.Change
		if s.Name != "" {
			first = "review: " + s.Name
		}
		first += " target: " + s.Target
		if s.Revision != "" {
			first += " rev: " + s.Revision
		}
		return first, nil
	}
	if s.Commit != "" {
		// Another commit: the worktree may have moved on, so the change is looked up there.
		sha, err := git(worktree, "rev-parse", "--verify", "-q", "--end-of-options", s.Commit+"^{commit}")
		if err != nil || sha == "" {
			return "", usagef("no commit %s in %s", s.Commit, worktree)
		}
		folder := "openspec/changes/" + s.Change
		if kind, err := git(worktree, "cat-file", "-t", sha+":./"+folder); err != nil || kind != "tree" {
			return "", usagef("no change %s in commit %s (%s)", s.Change, sha, folder)
		}
		return "change: " + s.Change + " commit: " + sha, nil
	}
	if err := CheckChange(worktree, s.Change); err != nil {
		return "", err
	}
	head, err := git(worktree, "rev-parse", "--verify", "-q", "HEAD^{commit}")
	if err != nil || head == "" {
		return "", usagef("a review names a commit; %s has none", worktree)
	}
	status, err := git(worktree, "status", "--porcelain")
	if err != nil {
		return "", fmt.Errorf("git status in %s: %v", worktree, err)
	}
	if status != "" {
		return "", usagef("%s has uncommitted changes; commit them so the reviewer reads what you mean, or name an earlier commit with --commit:\n%s", worktree, status)
	}
	return "change: " + s.Change + " commit: " + head, nil
}

// RequestReview sends a review request for of, looked up in worktree. again names the
// verdict this request answers (a re-review).
func RequestReview(root mail.Root, me, to, worktree string, of Subject, again, body string, cites ...string) (mail.SendResult, error) {
	if err := of.check(); err != nil {
		return mail.SendResult{}, err
	}
	first, err := of.firstLine(worktree)
	if err != nil {
		return mail.SendResult{}, err
	}
	var refs []string
	if again != "" {
		if _, err := original(root, me, again, "review_response", "--again"); err != nil {
			return mail.SendResult{}, err
		}
		refs = []string{again}
	}
	thread := "change/" + of.Change
	if of.Name != "" {
		thread = "review/" + of.Name
	}
	return root.Send(me, []string{to}, compose(first, "", body, cites...),
		mail.SendOptions{Kind: "review_request", Thread: thread, Refs: refs, Subject: first})
}

// Judge replies to a received review request with its first line and a verdict line.
func Judge(root mail.Root, me, id, action, body string, cites ...string) (mail.SendResult, error) {
	verdict, ok := Verdicts[action]
	if !ok {
		return mail.SendResult{}, usagef("unknown verdict %q (approve, changes)", action)
	}
	if needsReason[action] && strings.TrimSpace(body) == "" {
		return mail.SendResult{}, usagef("`review changes` needs a body: what must change")
	}
	msg, err := original(root, me, id, "review_request", "`orai review "+action+"`")
	if err != nil {
		return mail.SendResult{}, err
	}
	return root.Reply(me, id, compose(firstLine(msg.Body), verdictLine+verdict, body, cites...), "review_response")
}

// Item is one todo in the caller's mailbox with its latest answer.
type Item struct {
	ID         string `json:"id"`
	Direction  string `json:"direction"` // received or sent
	With       string `json:"with"`      // who sent it, or to whom
	Thread     string `json:"thread"`
	Line       string `json:"line"` // first line of the todo
	State      string `json:"state"`
	Created    string `json:"created"`
	AnsweredAt string `json:"answered_at,omitempty"`
	// SupersededBy is the request that replaced this one (state Superseded).
	SupersededBy string `json:"superseded_by,omitempty"`
}

// States of a listed todo that its answers did not end: replaced by a newer request, or
// marked handled on this computer. Settled is the third.
const (
	Superseded = "대체됨"
	MarkedDone = "닫음"
)

// Closed reports whether a todo's latest state ends it.
func Closed(state string) bool { return state == States["done"] || state == States["reject"] }

// List reads the caller's own mailbox only: todos received (answered by what the caller
// sent) and todos sent (answered by what the caller received). Only todos in the
// format `orai todo` writes are listed; all=false leaves out the ones Open counts as
// closed: done, refused, settled or replaced by their requester, or marked handled
// (marks). A todo sent to several recipients is done only when each of them closed it. A
// note to oneself, which Open leaves out, is listed.
func List(root mail.Root, me string, all bool, marks Marks) ([]Item, error) {
	received, sent, err := root.Mailbox(me)
	if err != nil {
		return nil, err
	}
	items := []Item{}
	both := append(append([]mail.Message{}, received...), sent...)
	through, successors := settledThrough(both), supersessions(both)
	collect := func(todos, answers []mail.Message, direction string) {
		for _, m := range todos {
			h := m.Header
			if h.Kind != "todo" || !todoLine.MatchString(firstLine(m.Body)) || (direction == "sent" && len(h.To) == 1 && h.To[0] == me) {
				continue // free-form or older todos are not tracked; a todo to oneself is listed once
			}
			item := Item{ID: h.ID, Direction: direction, Thread: h.Thread, Line: firstLine(m.Body), State: Pending, Created: h.Created}
			if direction == "received" {
				item.With = h.From
			} else {
				item.With = strings.Join(h.To, ", ")
			}
			var refs []mail.Message
			for _, a := range answers {
				// What me filed for itself (a follow-up notice) answers none of my requests.
				if contains(a.Header.Refs, h.ID) && !(direction == "sent" && a.Header.From == me) {
					refs = append(refs, a)
				}
			}
			closed := false
			if state, at := latestState(refs); state != "" {
				item.State, item.AnsweredAt, closed = state, at, Closed(state)
			}
			if label, done, _ := requestStatus(m, refs); done && !closed {
				item.State, closed = label, true // a closing label (AMQ) ends it too
			}
			settled := through
			if Kept(h.Labels) {
				settled = nil // a settle marker does not close a standing instruction
			}
			byRequester := isSettled(settled, h.From, me, h.Thread, h.ID)
			if direction == "sent" {
				undelivered := marks.Undelivered[h.ID]
				if perRecipient(m, me) != nil {
					// Several recipients: closed only when every one of them closed it.
					_, closed, _ = sentStatus(m, refs, me, undelivered, nil)
				}
				status, done, recipients := sentStatus(m, refs, me, undelivered, settled)
				byRequester = done && slices.ContainsFunc(recipients, func(r Recipient) bool { return r.Status == Settled })
				if !closed && !done && perRecipient(m, me) != nil {
					item.State = status
				}
			}
			if byRequester && !closed {
				item.State, closed = Settled, true
				if next := successors[h.ID]; next != "" {
					item.State, item.SupersededBy = Superseded, next
				}
			}
			if marks.Closed[h.ID] && !closed {
				item.State, closed = MarkedDone, true
			}
			if all || !closed {
				items = append(items, item)
			}
		}
	}
	collect(received, sent, "received")
	collect(sent, received, "sent")
	sort.SliceStable(items, func(i, j int) bool { return items[i].ID < items[j].ID }) // IDs start with the UTC time
	return items, nil
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

// Request is a request (question, todo, review request) still open in the caller's own
// mailbox: received and not closed by an answer of the caller's, or sent and not closed
// by an answer the caller received.
type Request struct {
	ID        string `json:"id"`
	Direction string `json:"direction"` // received or sent
	With      string `json:"with"`      // who sent it, or to whom
	Kind      string `json:"kind"`
	Thread    string `json:"thread"`
	Subject   string `json:"subject,omitempty"`
	Created   string `json:"created"`
	Status    string `json:"status"`
	// Since is when the request last moved: its latest answer, or when it was sent.
	Since string `json:"since"`
	// Recipients judges a sent request for each recipient; received requests have none.
	Recipients []Recipient `json:"recipients,omitempty"`
	Labels     []string    `json:"labels,omitempty"`
}

// KeptLabels mark what bulk clean-up leaves alone: standing instructions, their
// withdrawal, and handoff notes (AMQ #1984). Closing one by its ID still works.
var KeptLabels = []string{"pinned", "standing-order", "standing-order-withdrawn", HandoffLabel}

// HandoffLabel marks a role's handoff note to its next session.
const HandoffLabel = "handoff"

// Kept reports whether labels hold one of KeptLabels.
func Kept(labels []string) bool {
	for _, l := range labels {
		if contains(KeptLabels, l) {
			return true
		}
	}
	return false
}

// Recipient is one recipient of a sent request: its state (the closing answer's state
// once closed), whether it closed the request, and when it last answered.
type Recipient struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Closed     bool   `json:"closed"`
	AnsweredAt string `json:"answered_at,omitempty"`
}

// Marks are what this computer knows of requests beyond the mail: the ones marked
// handled (`orai inbox --close`) and, for sent ones, the recipients a partial delivery
// missed.
type Marks struct {
	Closed      map[string]bool
	Undelivered map[string][]string
}

// Statuses of an open request.
const (
	NoAnswer    = "답 없음"
	Unverified  = "답 있음, 상태 미확인"
	Answered    = "답함"
	Undelivered = "배달 안 됨"
)

// Replied are the statuses of a request answered only by what does not close it
// (progress, a question back, a deviation), by kind: what it still waits for. A todo
// says so with its state line, or is Unverified.
var Replied = map[string]string{
	"question":       "답함, 최종 답 대기",
	"decision":       "답함, 결정 대기",
	"review_request": "답함, 판정 대기",
	"todo":           Unverified,
}

// closingLabels are the labels AMQ's owner answers close a request with
// (internal/thread/obligation.go, OwnerCloses), by request kind.
var closingLabels = map[string][]string{
	"todo":           {"done", "merged", "closed", "wontfix"},
	"review_request": {"done", "merged", "closed"},
	"question":       {"done", "closed"},
	"decision":       {"done", "closed"},
}

// RequestKinds are the kinds a reply is owed to. A decision is one only as IsRequest
// says.
var RequestKinds = []string{"question", "decision", "todo", "review_request"}

// KindTitles are the words a person reads for each request kind.
var KindTitles = map[string]string{"question": "질문", "decision": "결정", "todo": "todo", "review_request": "검토"}

// DecisionThread starts the thread of a request for a decision.
const DecisionThread = "decision/"

// IsRequest reports whether h asks its recipient for an answer. The answer to a request
// for a decision is a decision on the same thread too (`orai reply` keeps the kind), and
// so is a settle marker; both carry refs, which a request does not.
func IsRequest(h mail.Header) bool {
	if h.Kind == "decision" {
		return strings.HasPrefix(h.Thread, DecisionThread) && len(h.Refs) == 0 && !contains(h.Labels, SettledThrough)
	}
	return contains(RequestKinds, h.Kind)
}

// Open lists the open requests in me's own mailbox: received ones (sent=false) or the
// ones me sent. A request closes only with the answer it asks for: an answer to a
// question; a decision or an answer to a request for a decision; a verdict line to a review request in the format `orai review` writes (a
// review_response to a free-form one); a latest state line of 완료 or 반려 to a todo,
// whatever the todo's own format (the line `orai todo done|reject` writes). Progress
// (수락, 막힘) closes nothing and is shown as the status; a request answered only by a
// reply that does not close it is shown as Replied. A todo or review request sent to
// several recipients is judged per recipient, counting only the answers each one sent,
// and closes when every recipient has closed it. closed are the requests marked handled
// on this computer (`orai inbox --close`) for this direction. No message is moved and
// no other mailbox is read.
func Open(root mail.Root, me string, sent bool, marks Marks) ([]Request, error) {
	received, outgoing, err := root.Mailbox(me)
	if err != nil {
		return nil, err
	}
	return OpenIn(received, outgoing, me, sent, marks), nil
}

// OpenIn is Open over a mailbox already read: what me received and what me sent.
func OpenIn(received, outgoing []mail.Message, me string, sent bool, marks Marks) []Request {
	closed := marks.Closed
	requests, answers, direction := received, outgoing, "received"
	if sent {
		requests, answers, direction = outgoing, received, "sent"
	}
	byRef := map[string][]mail.Message{}
	for _, a := range answers {
		if sent && a.Header.From == me {
			continue // a note me filed for itself (a follow-up notice) answers nothing
		}
		for _, ref := range a.Header.Refs {
			byRef[ref] = append(byRef[ref], a)
		}
	}
	through := settledThrough(append(append([]mail.Message{}, received...), outgoing...))
	open := []Request{}
	for _, m := range requests {
		h := m.Header
		if !IsRequest(h) {
			continue
		}
		toSelf := len(h.To) == 1 && h.To[0] == me && h.From == me
		if toSelf || closed[h.ID] || (!sent && h.From == me) {
			continue // a note to oneself owes nobody an answer
		}
		var status, at string
		var done bool
		var recipients []Recipient
		settled := through
		if Kept(h.Labels) {
			settled = nil // a settle marker does not close a standing instruction
		}
		if sent {
			status, done, recipients = sentStatus(m, byRef[h.ID], me, marks.Undelivered[h.ID], settled)
			_, _, at = requestStatus(m, byRef[h.ID])
		} else {
			if isSettled(settled, h.From, me, h.Thread, h.ID) {
				continue // the requester settled it
			}
			status, done, at = requestStatus(m, byRef[h.ID])
		}
		if done {
			continue
		}
		if at == "" {
			at = h.Created
		}
		r := Request{ID: h.ID, Direction: direction, Kind: h.Kind, Thread: h.Thread, Subject: h.Subject,
			Created: h.Created, Status: status, Since: at, With: h.From, Recipients: recipients, Labels: h.Labels}
		if sent {
			r.With = strings.Join(h.To, ", ")
		}
		open = append(open, r)
	}
	// Longest waiting first; IDs start with the UTC time and break ties.
	sort.SliceStable(open, func(i, j int) bool {
		a, _ := time.Parse(time.RFC3339Nano, open[i].Since)
		b, _ := time.Parse(time.RFC3339Nano, open[j].Since)
		if !a.Equal(b) {
			return a.Before(b)
		}
		return open[i].ID < open[j].ID
	})
	return open
}

// perRecipient lists who a sent request is judged for one by one: the recipients other
// than me, when there are two or more and the request is a todo or a review request. A
// question to several closes with any one answer, as before.
func perRecipient(m mail.Message, me string) []string {
	if m.Header.Kind != "todo" && m.Header.Kind != "review_request" {
		return nil
	}
	var to []string
	for _, r := range m.Header.To {
		if r != me && !contains(to, r) {
			to = append(to, r)
		}
	}
	if len(to) < 2 {
		return nil
	}
	return to
}

// sentStatus judges a request me sent: per recipient when it went to several (see
// perRecipient), otherwise against every answer as requestStatus does. It also returns
// each recipient's own state. undelivered are the recipients a partial delivery missed:
// shown as such and left out of the judgment.
func sentStatus(m mail.Message, answers []mail.Message, me string, undelivered []string, through map[string]string) (string, bool, []Recipient) {
	var recipients []Recipient
	var parts []string
	counted, closedCount, settled := 0, 0, 0
	for _, name := range recipientsOf(m, me) {
		if contains(undelivered, name) {
			recipients = append(recipients, Recipient{Name: name, Status: Undelivered})
			parts = append(parts, name+" "+Undelivered)
			continue
		}
		if isSettled(through, me, name, m.Header.Thread, m.Header.ID) {
			recipients = append(recipients, Recipient{Name: name, Status: Settled, Closed: true})
			parts = append(parts, name+" "+Settled)
			counted++
			closedCount++
			settled++
			continue
		}
		var mine []mail.Message
		for _, a := range answers {
			if a.Header.From == name {
				mine = append(mine, a)
			}
		}
		status, done, at := requestStatus(m, mine)
		recipients = append(recipients, Recipient{Name: name, Status: status, Closed: done, AnsweredAt: at})
		parts = append(parts, name+" "+status)
		counted++
		if done {
			closedCount++
		}
	}
	if perRecipient(m, me) == nil {
		if counted > 0 && settled == counted {
			return "", true, recipients
		}
		status, done, _ := requestStatus(m, answers)
		return status, done, recipients
	}
	if closedCount == counted {
		return "", true, recipients
	}
	return fmt.Sprintf("%d명 중 %d명 닫힘 · %s", counted, closedCount, strings.Join(parts, " · ")), false, recipients
}

// recipientsOf lists the recipients of a message other than me, once each.
func recipientsOf(m mail.Message, me string) []string {
	var to []string
	for _, r := range m.Header.To {
		if r != me && !contains(to, r) {
			to = append(to, r)
		}
	}
	return to
}

// latestState is the newest state line among answers (any sender), and when it came.
func latestState(answers []mail.Message) (string, string) {
	var latest time.Time
	state, at := "", ""
	for _, a := range answers {
		s := lineAfterFirst(a.Body, stateLine)
		if s == "" {
			continue
		}
		t, _ := time.Parse(time.RFC3339Nano, a.Header.Created)
		if state == "" || t.After(latest) {
			latest, state, at = t, s, a.Header.Created
		}
	}
	return state, at
}

// requestStatus judges one request against the answers that refer to it. A closed
// request's status is the state of the answer that closed it. at is when the latest
// answer came ("" without one).
func requestStatus(m mail.Message, answers []mail.Message) (status string, closed bool, at string) {
	for _, a := range answers {
		if a.Header.Created > at {
			at = a.Header.Created
		}
	}
	for _, a := range answers {
		for _, label := range a.Header.Labels {
			if contains(closingLabels[m.Header.Kind], label) {
				return label, true, at
			}
		}
	}
	line := firstLine(m.Body)
	switch m.Header.Kind {
	case "question":
		for _, a := range answers {
			if a.Header.Kind == "answer" {
				return Answered, true, at
			}
		}
	case "decision":
		for _, a := range answers {
			if a.Header.Kind == "decision" || a.Header.Kind == "answer" {
				return Answered, true, at
			}
		}
	case "review_request":
		formatted := reviewLine.MatchString(line)
		for _, a := range answers {
			if verdict := lineAfterFirst(a.Body, verdictLine); formatted && verdict != "" {
				return verdict, true, at
			}
			if !formatted && a.Header.Kind == "review_response" {
				return Answered, true, at
			}
		}
	case "todo":
		state, _ := latestState(answers)
		if Closed(state) {
			return state, true, at
		}
		if state != "" {
			return state, false, at
		}
	}
	for _, a := range answers {
		if contains(m.Header.To, a.Header.From) && contains(a.Header.To, m.Header.From) {
			return Replied[m.Header.Kind], false, at
		}
	}
	return NoAnswer, false, at
}

// Unanswered counts the open requests me received, by kind (Open's judgment).
func Unanswered(root mail.Root, me string, closed map[string]bool) (map[string]int, error) {
	open, err := Open(root, me, false, Marks{Closed: closed})
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, r := range open {
		counts[r.Kind]++
	}
	return counts, nil
}

// LoadClosed reads the requests marked handled on this computer (`orai inbox --close`).
func LoadClosed(path string) (map[string]bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]bool{}, nil
	}
	if err != nil {
		return nil, err
	}
	var marks map[string]string
	if err := json.Unmarshal(data, &marks); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	closed := map[string]bool{}
	for id := range marks {
		closed[id] = true
	}
	return closed, nil
}

// MarkClosed records id as handled at now in path (ID → time); marking twice keeps one.
func MarkClosed(path, id string, now time.Time) error {
	_, err := MarkClosedAll(path, []string{id}, now)
	return err
}

// MarkClosedAll records every id as handled at now in path in one write and returns how
// many were not marked before.
func MarkClosedAll(path string, ids []string, now time.Time) (int, error) {
	marks := map[string]string{}
	if data, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(data, &marks); err != nil {
			return 0, fmt.Errorf("%s: %w", path, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	added := 0
	for _, id := range ids {
		if _, done := marks[id]; done {
			continue
		}
		marks[id] = now.UTC().Format(time.RFC3339)
		added++
	}
	if added == 0 {
		return 0, nil
	}
	return added, state.WriteJSON(path, marks)
}

// BatchItem is one todo of `orai todo --batch`: to whom, about what (a change and
// optionally a task, or a short name), and the body or a file holding it.
type BatchItem struct {
	To     string `json:"to"`
	Change string `json:"change,omitempty"`
	Task   string `json:"task,omitempty"`
	Name   string `json:"name,omitempty"`
	Body   string `json:"body,omitempty"`
	File   string `json:"file,omitempty"`
}

// BatchResult is what became of one item: sent, skipped (already sent; ID is the earlier
// message) or failed (Reason says why).
type BatchResult struct {
	Item   int    `json:"item"` // from 1, in the list's order
	To     string `json:"to"`
	Thread string `json:"thread"`
	ID     string `json:"id,omitempty"`
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
	// Delivery is set for a partial result: who got it and who did not.
	Delivery *mail.Delivery `json:"delivery,omitempty"`
}

// ParseBatch reads a JSON array of items; an unknown key is an error.
func ParseBatch(data []byte) ([]BatchItem, error) {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	var items []BatchItem
	if err := dec.Decode(&items); err != nil {
		return nil, usagef("the batch must be a JSON array of {to, change[, task] | name, body | file}: %v", err)
	}
	if len(items) == 0 {
		return nil, usagef("the batch is empty")
	}
	return items, nil
}

// Ref is the item's subject, checked as the single-todo command checks it.
func (b BatchItem) Ref() (Ref, error) {
	switch {
	case b.Change != "" && b.Name != "":
		return Ref{}, usagef("give change or name, not both")
	case b.Name != "":
		if b.Task != "" {
			return Ref{}, usagef("task goes with change, not name")
		}
		return NameRef(b.Name)
	case b.Change != "":
		text := b.Change
		if b.Task != "" {
			text += ":" + b.Task
		}
		return ParseRef(text)
	}
	return Ref{}, usagef("give change (and optionally task) or name")
}

// SentTodos indexes the todos me already sent by recipient, thread and first line, so a
// batch run again sends only what did not go out the first time. A todo to several is
// indexed for each recipient that got it; undelivered are those a partial delivery
// missed.
func SentTodos(root mail.Root, me string, undelivered map[string][]string) (map[string]string, error) {
	_, sent, err := root.Mailbox(me)
	if err != nil {
		return nil, err
	}
	index := map[string]string{}
	for _, m := range sent {
		h := m.Header
		if h.Kind != "todo" {
			continue
		}
		for _, to := range recipientsOf(m, "") { // a todo to oneself counts too
			if contains(undelivered[h.ID], to) {
				continue
			}
			key := TodoKey(to, h.Thread, firstLine(m.Body))
			if earlier, seen := index[key]; !seen || h.ID < earlier {
				index[key] = h.ID // the first one sent (IDs start with the UTC time)
			}
		}
	}
	return index, nil
}

// LoadUndelivered reads the recipients partial deliveries missed (message ID → handles).
func LoadUndelivered(path string) (map[string][]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string][]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	marks := map[string][]string{}
	if err := json.Unmarshal(data, &marks); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return marks, nil
}

// RecordUndelivered adds the recipients a partial delivery of id missed to path.
func RecordUndelivered(path, id string, handles []string) error {
	marks, err := LoadUndelivered(path)
	if err != nil {
		return err
	}
	for _, h := range handles {
		if !contains(marks[id], h) {
			marks[id] = append(marks[id], h)
		}
	}
	return state.WriteJSON(path, marks)
}

// TodoKey identifies a todo for SentTodos: recipient, thread and first line.
func TodoKey(to, thread, line string) string { return to + "\x00" + thread + "\x00" + line }
