// Package board gathers where the project's work stands from what is already on disk:
// open requests of every mailbox, OpenSpec changes, jobs. It reads and never receives,
// closes, sends or stores anything, and takes from a request only its header and the
// status judged from its answers: no subject and no body.
package board

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/work"
)

const (
	silentAfter    = 24 * time.Hour // an accepted request without news for longer
	failuresWithin = 24 * time.Hour
	failuresShown  = 3
)

// Board is the project's work as seen by Me. An absent group has nothing to show;
// Unknown says what could not be read.
type Board struct {
	Me      string    `json:"me"`
	Mine    *Mine     `json:"mine,omitempty"`
	Stalled []Request `json:"stalled,omitempty"`
	Waiting []Request `json:"waiting,omitempty"`
	Changes []Change  `json:"changes,omitempty"`
	Jobs    []Job     `json:"jobs,omitempty"`
	Unknown []Unknown `json:"unknown,omitempty"`
}

// Mine is what waits for Me: unread messages and open requests, null when not known, and
// the works Me left an open handoff note on.
type Mine struct {
	New      *int      `json:"new"`
	Requests []Request `json:"requests"`
	Handoffs []Handoff `json:"handoffs,omitempty"`
}

// Handoff is an open handoff note of Me, without what it says.
type Handoff struct {
	ID      string `json:"id"`
	Work    string `json:"work"` // "" for the role's default handoff
	Created string `json:"created"`
}

// Request is an open request, by its header and the status judged.
type Request struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	From    string `json:"from"`
	To      string `json:"to"`
	Thread  string `json:"thread"`
	Status  string `json:"status"`
	Created string `json:"created"`
	// Since is when the request last moved: its latest answer, or when it was sent.
	Since string `json:"since"`
	Late  bool   `json:"late,omitempty"` // past the requester's follow-up deadline
	// Reasons are the facts that put the request under Stalled, Next what to run.
	Reasons []Reason `json:"reasons,omitempty"`
	Next    string   `json:"next,omitempty"`
}

// Reason is one fact: not_running, suspended, turn_cut, unreceived, late, blocked or
// silent.
type Reason struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// Change is an active OpenSpec change and the roles whose worktree has it so.
type Change struct {
	openspec.Change
	Roles []string `json:"roles,omitempty"`
}

// Job is a job under way, or one that failed lately.
type Job struct {
	ID            string         `json:"id"`
	Task          string         `json:"task"`
	Role          string         `json:"role,omitempty"`
	Status        string         `json:"status"`
	Since         string         `json:"since"` // when it was asked for, started or ended, by Status
	WaitingReason string         `json:"waiting_reason,omitempty"`
	WaitingOn     *job.WaitingOn `json:"waiting_on,omitempty"`
}

// Groups an Unknown belongs to.
const (
	GroupMine    = "mine"
	GroupWaiting = "waiting"
	GroupChanges = "changes"
	GroupJobs    = "jobs"
)

// Unknown is something that could not be read, never shown as none.
type Unknown struct {
	Group  string `json:"group"`
	What   string `json:"what"`
	Reason string `json:"reason"`
}

func (b *Board) unknown(group, what string, err error) {
	reason, _, _ := strings.Cut(err.Error(), "\n")
	b.Unknown = append(b.Unknown, Unknown{group, what, reason})
}

// Collect reads the whole board for me (a role, or the user).
func Collect(p *project.Project, me string, now time.Time) Board {
	b := Board{Me: me}
	b.requests(p, now)
	b.changes(p)
	b.jobs(p, now)
	return b
}

// CollectChanges reads only the changes.
func CollectChanges(p *project.Project, me string) Board {
	b := Board{Me: me}
	b.changes(p)
	return b
}

func (b *Board) requests(p *project.Project, now time.Time) {
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return
	}
	deadlines := work.NewDeadlines(root)
	open := map[string][]work.Request{}
	var pending *int
	var handoffs []Handoff
	for _, handle := range p.Config.Handles() {
		group := GroupWaiting
		if handle == b.Me {
			group = GroupMine
			if ids, err := root.Pending(handle); err != nil {
				b.unknown(group, handle+"의 새 메시지", err)
			} else {
				n := len(ids)
				pending = &n
			}
		}
		received, sent, malformed, err := root.MailboxCounted(handle)
		if err != nil {
			b.unknown(group, handle+"의 메일함", err)
			continue
		}
		deadlines.Add(handle, received)
		if handle == b.Me {
			for _, h := range work.HandoffsIn(received, handle) {
				if !h.Closed {
					handoffs = append(handoffs, Handoff{ID: h.ID, Work: h.Work, Created: h.Created})
				}
			}
		}
		if malformed > 0 {
			b.unknown(group, fmt.Sprintf("%s의 메시지 %d개", handle, malformed), fmt.Errorf("형식이 깨진 파일"))
		}
		closed, err := runtime.ClosedRequests(p, handle)
		if err != nil {
			b.unknown(group, handle+"의 닫기 표시", err)
			continue
		}
		open[handle] = work.OpenIn(received, sent, handle, false, work.Marks{Closed: closed})
	}
	for _, handle := range p.Config.Handles() {
		var session *runtime.RoleStatus
		if role, ok := p.Config.Roles[handle]; ok && handle != b.Me && len(open[handle]) > 0 {
			s := runtime.SessionState(p, role)
			session = &s
		}
		for _, r := range open[handle] {
			item := Request{ID: r.ID, Kind: r.Kind, From: r.With, To: handle, Thread: r.Thread,
				Status: status(r.Status), Created: r.Created, Since: r.Since}
			if due, ok := deadlines.Of(r.With, r.ID); ok && now.After(due) {
				item.Late = true
			}
			if handle == b.Me {
				if b.Mine == nil {
					b.Mine = &Mine{}
				}
				b.Mine.Requests = append(b.Mine.Requests, item)
				continue
			}
			item.Reasons, item.Next = stalled(item, session, now)
			if len(item.Reasons) > 0 {
				b.Stalled = append(b.Stalled, item)
			} else {
				b.Waiting = append(b.Waiting, item)
			}
		}
	}
	if b.Mine == nil && (pending != nil && *pending > 0 || len(handoffs) > 0) {
		b.Mine = &Mine{}
	}
	if b.Mine != nil {
		b.Mine.New, b.Mine.Handoffs = pending, handoffs
		if _, read := open[b.Me]; read && b.Mine.Requests == nil {
			b.Mine.Requests = []Request{}
		}
	}
	oldestFirst(b.Stalled)
	oldestFirst(b.Waiting)
}

// status is the judged status when it is one of Orai's own words. A todo's status comes
// from the `상태:` line of an answer's body, where anything may be written.
func status(s string) string {
	switch s {
	case work.NoAnswer, work.Unverified, work.States["accept"], work.States["block"]:
		return s
	}
	for _, replied := range work.Replied {
		if s == replied {
			return s
		}
	}
	return work.Unverified
}

// stalled lists the facts that say a request someone else holds may not move, and the
// command for the first of them. session is nil for the user, who has none.
func stalled(r Request, session *runtime.RoleStatus, now time.Time) (reasons []Reason, next string) {
	add := func(code, text, command string) {
		reasons = append(reasons, Reason{code, text})
		if next == "" {
			next = command
		}
	}
	trace := "orai trace " + mail.ShortID(r.ID)
	if session != nil {
		switch {
		case !session.Running:
			add("not_running", r.To+" 실행 중 아님", "orai "+r.To)
		case session.Suspended:
			add("suspended", r.To+" 일시정지", r.To+" 터미널에서 fg")
		case session.TurnCut != nil:
			add("turn_cut", fmt.Sprintf("%s의 마지막 턴 끊김 %s 전", r.To, work.FormatAge(now.Sub(session.TurnCut.At))), "orai status "+r.To)
		}
		if at, ok := session.Unreceived[r.ID]; ok && now.Sub(at) >= runtime.StaleNotice {
			add("unreceived", fmt.Sprintf("알렸지만 받지 않음 %s", work.FormatAge(now.Sub(at))), "orai status "+r.To)
		}
	}
	if r.Late {
		add("late", "시한 지남", trace)
	}
	since, err := time.Parse(time.RFC3339Nano, r.Since)
	switch {
	case r.Status == work.States["block"]:
		add("blocked", "막힘", trace)
	case r.Status == work.States["accept"] && err == nil && now.Sub(since) > silentAfter:
		add("silent", "수락 뒤 "+work.FormatAge(now.Sub(since))+" 동안 회신 없음", trace)
	}
	return reasons, next
}

func oldestFirst(requests []Request) {
	sort.SliceStable(requests, func(i, j int) bool {
		a, _ := time.Parse(time.RFC3339Nano, requests[i].Since)
		b, _ := time.Parse(time.RFC3339Nano, requests[j].Since)
		if !a.Equal(b) {
			return a.Before(b)
		}
		return requests[i].ID < requests[j].ID
	})
}

func (b *Board) changes(p *project.Project) {
	if p.Config.OpenSpec == nil {
		return
	}
	// Each folder once, with the roles that work there.
	var dirs []string
	roles := map[string][]string{}
	visit := func(worktree string) string {
		dir := filepath.Join(p.Root, worktree)
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dir = resolved
		}
		if !slices.Contains(dirs, dir) {
			dirs = append(dirs, dir)
		}
		return dir
	}
	for _, name := range p.Config.RoleNames() {
		dir := visit(p.Config.Roles[name].Worktree)
		roles[dir] = append(roles[dir], name)
	}
	if len(dirs) == 0 {
		visit(".")
	}
	for _, dir := range dirs {
		changes, _, err := openspec.Progress(p.Config.OpenSpec, dir)
		if err != nil {
			what := strings.Join(roles[dir], ", ")
			if what == "" {
				what = "프로젝트 폴더"
			}
			b.unknown(GroupChanges, what, err)
			continue
		}
		for _, c := range changes {
			if i := slices.IndexFunc(b.Changes, func(have Change) bool { return have.Change == c }); i >= 0 {
				b.Changes[i].Roles = append(b.Changes[i].Roles, roles[dir]...)
				continue
			}
			b.Changes = append(b.Changes, Change{Change: c, Roles: slices.Clone(roles[dir])})
		}
	}
}

func (b *Board) jobs(p *project.Project, now time.Time) {
	since := now.Add(-failuresWithin)
	records, damaged, err := job.Recent(p, since)
	if err != nil {
		b.unknown(GroupJobs, "job 기록", err)
		return
	}
	for _, d := range damaged {
		b.unknown(GroupJobs, d.ID, d.Err)
	}
	var running, waiting, failed []Job
	for _, r := range records {
		j := Job{ID: r.ID, Task: r.Task, Role: r.Role, Status: r.Status, Since: r.CreatedAt}
		if r.StartedAt != "" {
			j.Since = r.StartedAt
		}
		if r.EndedAt != "" {
			j.Since = r.EndedAt
		}
		switch r.Status {
		case job.Running:
			running = append(running, j)
		case job.Waiting:
			j.WaitingReason, j.WaitingOn = r.WaitingReason, r.WaitingOn
			waiting = append(waiting, j)
		case job.Passed, job.Cancelled:
		default:
			if at, err := time.Parse(time.RFC3339Nano, j.Since); err != nil || !at.Before(since) {
				failed = append(failed, j)
			}
		}
	}
	sort.SliceStable(failed, func(i, j int) bool { return failed[i].Since > failed[j].Since })
	if len(failed) > failuresShown {
		failed = failed[:failuresShown]
	}
	b.Jobs = slices.Concat(running, waiting, failed)
}
