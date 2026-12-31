package runtime

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/work"
)

// A role can open a request, do the work and end its turn without a word to the one who
// asked (#228). When it does, the Stop hook keeps the turn going once and names what was
// not answered. A request is named once ever: the record is written first, and nothing is
// said when it cannot be. Whatever goes wrong, the turn ends as it would have.

const (
	remindRows   = 3
	remindWithin = 14 * 24 * time.Hour // older ones are handled elsewhere or forgotten for good
)

// RemindLimit bounds the mailbox read at a turn's end: about 0.16 s for 4,200 messages. A
// variable for tests.
var RemindLimit = 500 * time.Millisecond

// remindUnanswered writes the Stop hook's answer that keeps the turn going, or nothing.
// event is a Stop of the role's own conversation in the current run.
func remindUnanswered(p *project.Project, role string, event map[string]any, out io.Writer) {
	if active, _ := event["stop_hook_active"].(bool); active {
		return // this turn was already kept going
	}
	type found struct {
		open     []work.Request
		reminded map[string]any
		err      error
	}
	read, opened := make(chan found, 1), openedRequests
	path := p.RoleFiles(role).Reminded()
	go func() {
		var f found
		if f.reminded, f.err = state.ReadJSON(path); f.err == nil {
			f.open, f.err = opened(p, role)
		}
		read <- f
	}()
	var f found
	select {
	case f = <-read:
	case <-time.After(RemindLimit):
		return
	}
	if f.err != nil {
		return
	}
	now := Now()
	record := map[string]any{} // closed requests drop out
	var due []work.Request
	for _, r := range f.open {
		if at, ok := f.reminded[r.ID]; ok {
			record[r.ID] = at
		} else if created, err := time.Parse(time.RFC3339Nano, r.Created); r.Status == work.NoAnswer && !work.Kept(r.Labels) &&
			err == nil && now.Sub(created) <= remindWithin {
			due = append(due, r)
			record[r.ID] = float64(now.Unix())
		}
	}
	if len(due) == 0 {
		if len(f.reminded) > 0 && len(record) == 0 {
			_ = os.Remove(path)
		} else if len(record) != len(f.reminded) {
			_ = state.WriteJSON(path, record)
		}
		return
	}
	if state.WriteJSON(path, record) != nil {
		return
	}
	data, _ := json.Marshal(map[string]any{"decision": "block", "reason": reminder(due, now)})
	_, _ = fmt.Fprintln(out, string(data))
}

// openedRequests are the open requests role has received; one still unread has its notice.
// A variable for tests.
var openedRequests = func(p *project.Project, role string) ([]work.Request, error) {
	root := mail.Root(p.MailRoot())
	closed, err := ClosedRequests(p, role)
	if err != nil {
		return nil, err
	}
	pending, err := root.Pending(role)
	if err != nil {
		return nil, err
	}
	unread := map[string]bool{}
	for _, id := range pending {
		unread[id] = true
	}
	open, err := work.Open(root, role, false, work.Marks{Closed: closed})
	if err != nil {
		return nil, err
	}
	var opened []work.Request
	for _, r := range open {
		if !unread[r.ID] {
			opened = append(opened, r)
		}
	}
	return opened, nil
}

// reminder names the requests, longest waiting first, with the commands that answer each.
// It carries no subject or body.
func reminder(due []work.Request, now time.Time) string {
	sort.SliceStable(due, func(i, j int) bool { return due[i].ID < due[j].ID })
	lines := []string{fmt.Sprintf("오라이: 열어 보고 답하지 않은 요청 %d건. 요청마다 맞는 명령 하나를 실행하고 남은 일은 이어 한다. 사용자의 승인이 아니다.", len(due))}
	for i, r := range due {
		if i == remindRows {
			lines = append(lines, fmt.Sprintf("- 외 %d건: `orai inbox --open`", len(due)-i))
			break
		}
		id := mail.ShortID(r.ID)
		created, _ := time.Parse(time.RFC3339Nano, r.Created)
		lines = append(lines, fmt.Sprintf("- %s %s (%s, %s 전): %s", work.KindTitles[r.Kind], id, r.With,
			work.FormatAge(now.Sub(created)), strings.ReplaceAll(answers[r.Kind], "ID", id)))
	}
	return strings.Join(append(lines, "원문은 `orai read <ID>`로 읽는다."), "\n")
}

const progress = "하는 중 `orai reply ID '<진행 상황>' --kind status`"

// answers are the commands that answer a request of each kind.
var answers = map[string]string{
	"question":       "답 `orai reply ID '<답>'` · " + progress,
	"decision":       "결정 `orai reply ID '<결정>'` · " + progress,
	"review_request": "승인 `orai review approve ID` · 수정 요청 `orai review changes ID '<고칠 것>'` · " + progress,
	"todo":           "완료 `orai todo done ID '<결과>'` · 하는 중 `orai todo accept ID` · 막힘 `orai todo block ID '<이유>'`",
}
