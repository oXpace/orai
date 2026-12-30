package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/board"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/work"
)

const boardHelp = `usage: orai board [--json] [--project PATH]
       orai board --changes [--json] [--project PATH]

Where the project's work stands, read from what is already on disk. It receives,
closes and sends nothing and keeps no state. Groups with nothing to show are left out:

  내 차례         what waits for you (the role in a role session, else the user): new
                  messages, the requests you received and have not closed, and the
                  works you left an open handoff on
  멈춘 것         requests others hold that may not move, with the facts (its role is not
                  running, suspended, or had its last turn cut; announced 10 minutes ago
                  and not received; past its deadline; 막힘; accepted, then no answer for
                  a day) and one command to run next
  기다리는 요청   the other open requests, of every role and the user
  변경            with [integrations.openspec], the active changes in each role's worktree
                  with checked/total tasks; 보관 전 = every task checked, not archived;
                  과제 없음 = OpenSpec finds no task to count, which is not done
  job             running and waiting jobs, and the last 3 that failed within 24 hours

Requests are judged as each recipient's orai inbox --open does, oldest first. Of a
request only its ID, kind, sender, recipient, thread, status and time are shown, never
its subject or body. A group shows 10 entries, then how many more and the command that
lists them. What cannot be read shows as 확인 못 함 with the reason, not as none.

  --changes   only 변경, every change
  --json      everything as JSON, not cut to 10: me, mine (new, requests, handoffs), stalled,
              waiting, changes, jobs, unknown (what could not be read)
`

// boardRows is how many entries a group shows.
const boardRows = 10

func runBoard(argv []string, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "json": false, "changes": false})
	if err != nil {
		return exitUsage, err
	}
	if len(o.args) > 0 {
		return exitUsage, usagef("usage: orai board [--changes] [--json]")
	}
	p, me, code, err := mailIdentity(o, false)
	if err != nil {
		return code, err
	}
	if me == "" {
		me = config.UserHandle
		p.Next.User = true
	}
	now := time.Now()
	var b board.Board
	if o.flag("changes") {
		b = board.CollectChanges(p, me)
	} else {
		b = board.Collect(p, me, now)
	}
	for i, r := range b.Stalled {
		b.Stalled[i].Next = p.Next.Command(r.Next)
	}
	if o.flag("json") {
		return 0, printJSON(stdout, b)
	}
	text := boardText(b, p.Next, now, o.flag("changes"))
	if text == "" {
		text = "볼 것이 없다: 열린 요청, 활성 변경, 도는 job, 최근 실패한 job 없음\n"
		if o.flag("changes") {
			text = "활성 변경이 없다\n"
			if p.Config.OpenSpec == nil {
				text = "OpenSpec을 쓰지 않는다 (orai.toml에 [integrations.openspec] 없음)\n"
			}
		}
	}
	_, err = io.WriteString(stdout, text)
	return 0, err
}

// boardText writes the groups that have something to show, a blank line between them.
func boardText(b board.Board, next project.Next, now time.Time, all bool) string {
	var groups []string
	cut := func(rows []string, more string) []string {
		if !all && len(rows) > boardRows {
			rows = append(rows[:boardRows:boardRows], fmt.Sprintf("외 %d건 → %s", len(rows)-boardRows, next.Command(more)))
		}
		return rows
	}
	add := func(title string, rows []string, keys ...string) {
		for _, u := range b.Unknown {
			if contains(keys, u.Group) {
				rows = append(rows, fmt.Sprintf("%s: 확인 못 함 (%s)", u.What, u.Reason))
			}
		}
		if len(rows) > 0 {
			groups = append(groups, title+"\n  "+strings.Join(rows, "\n  ")+"\n")
		}
	}
	count := func(title string, n int) string {
		if n == 0 {
			return title
		}
		return fmt.Sprintf("%s %d", title, n)
	}
	list := func(requests []board.Request) []string {
		var rows []string
		for _, r := range requests {
			rows = append(rows, requestRow(r, now))
		}
		return rows
	}

	if b.Mine != nil {
		title := count("내 차례", len(b.Mine.Requests))
		if b.Mine.New != nil && *b.Mine.New > 0 {
			title += fmt.Sprintf(" · 새 메시지 %d → %s", *b.Mine.New, next.Command("orai inbox"))
		}
		rows := list(b.Mine.Requests)
		if len(rows) == 0 {
			rows = []string{"답할 요청 없음"}
			if b.Mine.Requests == nil {
				rows = nil
			}
		}
		var notes []string
		for _, h := range b.Mine.Handoffs {
			notes = append(notes, fmt.Sprintf("인계  %s  %s%s → %s", mail.ShortID(h.ID), workName(h.Work), sinceText(h.Created, now), next.Command(handoffCommand("show", h.Work))))
		}
		add(title, append(cut(rows, "orai inbox --open"), cut(notes, "orai handoff --list")...), board.GroupMine)
	} else {
		add("내 차례", nil, board.GroupMine)
	}
	add(count("멈춘 것", len(b.Stalled)), cut(list(b.Stalled), "orai board --json"))
	add(count("기다리는 요청", len(b.Waiting)), cut(list(b.Waiting), "orai board --json"), board.GroupWaiting)

	left, complete, width := 0, 0, 0
	for _, c := range b.Changes {
		left += c.Total - c.Completed
		width = max(width, len(c.Name))
		if c.Complete {
			complete++
		}
	}
	var changes []string
	for _, c := range b.Changes {
		progress := fmt.Sprintf("%d/%d", c.Completed, c.Total)
		if c.Total == 0 {
			progress = "과제 없음" // OpenSpec's no-tasks: nothing to count, so nothing is done
		}
		row := fmt.Sprintf("%-*s  %s", width, c.Name, progress)
		if c.Complete {
			row += "  보관 전"
		}
		if len(c.Roles) > 0 {
			row += "  " + strings.Join(c.Roles, ", ")
		}
		changes = append(changes, row)
	}
	title := count("변경", len(changes))
	if left > 0 {
		title += fmt.Sprintf(" · 남은 과제 %d", left)
	}
	if complete > 0 {
		title += fmt.Sprintf(" · 보관 전 %d", complete)
	}
	add(title, cut(changes, "orai board --changes"), board.GroupChanges)

	var jobs []string
	for _, j := range b.Jobs {
		jobs = append(jobs, jobRow(j, now))
	}
	add(count("job", len(jobs)), cut(jobs, "orai job list"), board.GroupJobs)
	return strings.Join(groups, "\n")
}

func requestRow(r board.Request, now time.Time) string {
	row := fmt.Sprintf("%s  %s  %s → %s  %s  %s", work.KindTitles[r.Kind], mail.ShortID(r.ID), r.From, r.To, r.Thread, r.Status)
	row += sinceText(r.Since, now)
	if len(r.Reasons) == 0 {
		if r.Late {
			row += " · 시한 지남"
		}
		return row
	}
	var facts []string
	for _, reason := range r.Reasons {
		facts = append(facts, reason.Text)
	}
	return row + "\n      " + strings.Join(facts, " · ") + " → " + r.Next
}

func jobRow(j board.Job, now time.Time) string {
	status := j.Status
	switch status {
	case job.Running:
		status = "실행 중"
	case job.Waiting:
		status = "대기"
	}
	row := fmt.Sprintf("%s  %s  %s", status, j.Task, j.ID)
	if j.Role != "" {
		row += "  " + j.Role
	}
	row += sinceText(j.Since, now)
	if w := waitingText(job.View{Record: job.Record{Status: j.Status, WaitingReason: j.WaitingReason, WaitingOn: j.WaitingOn}}); w != "" {
		row += "  [" + w + "]"
	}
	return row
}

// sinceText is " · 3시간" for a time that long ago, "" for one it cannot read.
func sinceText(since string, now time.Time) string {
	at, err := time.Parse(time.RFC3339Nano, since)
	if err != nil {
		return ""
	}
	return " · " + work.FormatAge(now.Sub(at))
}
