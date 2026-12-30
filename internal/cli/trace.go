package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/providers"
	"github.com/oXpace/orai/internal/work"
)

const traceHelp = `usage: orai trace <message ID> [--json]

Follow one message through the evidence already on disk: it changes nothing, retries
nothing and infers nothing it has no record of (AMQ ` + "`amq trace`" + `).

  적재   the sender's copy in outbox/sent and its header (from, to, kind, thread)
  배달   each recipient's copy: not yet received (inbox/new), received (inbox/cur), dlq
  알림   each recipient's notified ledger (.orai/roles/<role>.notified.jsonl): when,
         by which provider, process and run (nonce) the ID was announced
  수신   each recipient's drained receipt
  회신   messages whose refs name this one, in any mailbox

Only headers of other mailboxes are read; no body is shown. Each step says evidence,
no_evidence or error, and what to do next when there is none. A message with no
evidence at all still prints the result and where it looked (mailbox root, mailboxes,
folders), then exits 3: not found there is not the same as never sent.

  --json   schema orai/trace/v1
`

const exitNotFound = 3

// Leg is one step of a trace.
type Leg struct {
	Status   string `json:"status"` // evidence, no_evidence, error
	Evidence []any  `json:"evidence"`
	Detail   string `json:"detail,omitempty"`
	NextStep string `json:"next_step,omitempty"`
}

// traceReport is the orai/trace/v1 result.
type traceReport struct {
	Schema    string         `json:"schema"`
	MessageID string         `json:"message_id"`
	Status    string         `json:"status"` // found, partial, not_found
	Legs      map[string]Leg `json:"legs"`
	// Searched is where the message was looked for; only when it was not (all) found.
	Searched *traceSearched `json:"searched,omitempty"`
}

type traceSearched struct {
	Root      string   `json:"root"`
	Mailboxes []string `json:"mailboxes"`
	Folders   []string `json:"folders"`
}

var legOrder = []struct{ key, title string }{
	{"message", "적재"}, {"delivery", "배달"}, {"notification", "알림"}, {"receipt", "수신"}, {"reply", "회신"},
}

func runTrace(argv []string, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "as": true, "json": false})
	if err != nil {
		return exitUsage, err
	}
	if len(o.args) != 1 {
		return exitUsage, usagef("usage: orai trace <message ID> [--json] (`orai trace --help`)")
	}
	p, _, code, err := mailIdentity(o, false)
	if err != nil {
		return code, err
	}
	root := mail.Root(p.MailRoot())
	if !root.Initialized() {
		return 1, fmt.Errorf("no mailboxes yet at %s", p.MailRoot())
	}
	id, err := root.TraceID(o.args[0])
	if err != nil {
		return 1, err
	}
	traced, err := root.Trace(id)
	if err != nil {
		return 1, err
	}
	report := buildTrace(p, traced)
	if o.flag("json") {
		if err := printJSON(stdout, report); err != nil {
			return 1, err
		}
	} else {
		printTrace(stdout, report)
	}
	if report.Status == "not_found" {
		return exitNotFound, nil
	}
	return 0, nil
}

func searched(p *project.Project, t mail.Traced) *traceSearched {
	handles := t.Handles
	if handles == nil {
		handles = []string{}
	}
	return &traceSearched{Root: filepath.Join(p.MailRoot(), "agents"), Mailboxes: handles,
		Folders: append(append([]string{}, mail.TraceLeaves...), "receipts")}
}

func leg(evidence []any, detail, next string) Leg {
	if evidence == nil {
		evidence = []any{}
	}
	if len(evidence) > 0 {
		return Leg{Status: "evidence", Evidence: evidence, Detail: detail}
	}
	return Leg{Status: "no_evidence", Evidence: evidence, Detail: detail, NextStep: next}
}

func buildTrace(p *project.Project, t mail.Traced) traceReport {
	report := traceReport{Schema: "orai/trace/v1", MessageID: t.ID, Status: "found", Legs: map[string]Leg{}}

	// 적재: the sender's outbox copy; without one, any readable copy still tells the header.
	var header *mail.Header
	var sent []any
	var unreadable []string
	for _, c := range t.Copies {
		if c.Err != "" {
			unreadable = append(unreadable, c.Handle+" "+c.Leaf+": "+c.Err)
			continue
		}
		if c.Leaf == "outbox/sent" {
			h := c.Header
			header = &h
			sent = append(sent, copyEvidence(c))
		}
	}
	detail := ""
	if header == nil {
		for _, c := range t.Copies {
			if c.Err == "" {
				h := c.Header
				header = &h
				detail = "보낸 쪽 사본(outbox/sent)은 없고 받는 쪽 사본만 있음"
				break
			}
		}
	}
	message := leg(sent, detail, "ID를 확인한다(전체 ID나 끝 8자리). 이 프로젝트 메일함만 찾는다")
	if len(unreadable) > 0 {
		if message.Detail != "" {
			message.Detail += "; "
		}
		message.Detail += "헤더를 읽지 못한 사본: " + strings.Join(unreadable, "; ")
		if len(sent) == 0 {
			message.Status, message.NextStep = "error", fmt.Sprintf("읽지 못한 사본은 그 ID의 %s나 %s이 dlq로 옮긴다. 파일을 직접 확인한다",
				p.Next.Command("orai inbox"), p.Next.Command("orai inbox --all"))
		}
	}
	report.Legs["message"] = message
	if header == nil && len(t.Copies) > 0 {
		// Copies exist but no header can be read: recipients come from where the files are.
		header = &mail.Header{}
		seen := map[string]bool{}
		for _, c := range t.Copies {
			if c.Leaf != "outbox/sent" && !seen[c.Handle] {
				seen[c.Handle] = true
				header.To = append(header.To, c.Handle)
			}
		}
	}
	if header == nil {
		report.Status = "not_found"
		for _, l := range legOrder[1:] {
			report.Legs[l.key] = leg(nil, "메시지를 찾지 못함", "먼저 ID를 확인한다")
		}
		if len(t.Errors) > 0 {
			report.Status = "partial"
		}
		report.Searched = searched(p, t)
		return report
	}
	recipients := header.To

	// 배달: each recipient's copy.
	var delivery []any
	var missing []string
	for _, r := range recipients {
		state, unreadableCopy := "not_found", ""
		for _, c := range t.Copies {
			if c.Handle == r && c.Leaf != "outbox/sent" {
				state = map[string]string{"inbox/new": "unread", "inbox/cur": "received", "dlq/new": "dlq", "dlq/cur": "dlq"}[c.Leaf]
				unreadableCopy = c.Err
			}
		}
		if state == "not_found" {
			missing = append(missing, r)
			continue
		}
		entry := map[string]any{"recipient": r, "state": state}
		if unreadableCopy != "" {
			entry["error"] = unreadableCopy
		}
		delivery = append(delivery, entry)
	}
	detail = ""
	if len(missing) > 0 {
		detail = "메일함에 사본이 없는 수신자: " + strings.Join(missing, ", ")
	}
	report.Legs["delivery"] = leg(delivery, detail,
		"보낸 쪽 결과를 본다: 배달하지 못한 수신자는 "+p.Next.Command("orai inbox --open --sent")+"에 '배달 안 됨'으로 남는다")

	// 알림: each recipient's ledger, every record (a new run re-announces under its nonce).
	var notified []any
	var notes []string
	errorSeen := false
	for _, r := range recipients {
		records, ledger, err := providers.ReadLedger(p.RoleFiles(r), t.ID)
		if err != nil {
			errorSeen = true
			notes = append(notes, r+": 알림 기록을 읽지 못함 ("+err.Error()+")")
			continue
		}
		for _, rec := range records {
			entry := map[string]any{"recipient": r, "at": rec.At, "provider": rec.Provider, "pid": rec.PID, "nonce": rec.Nonce}
			if rec.ReRing {
				entry["re_ring"] = true
			}
			notified = append(notified, entry)
		}
		if ledger != providers.LedgerRecord {
			notes = append(notes, r+": "+map[string]string{
				providers.LedgerAbsent:   "알림 기록 파일 없음",
				providers.LedgerNoRecord: "알림 기록 파일은 있지만 이 ID는 없음",
			}[ledger])
		}
	}
	if header.Notify == mail.NotifyPassive {
		notes = append(notes, "passive 메시지라 혼자서는 알리지 않는다(다음에 깨우는 메시지와 함께 받는다)")
	} else if len(notified) == 0 && providers.GroupOf(mail.Head{Kind: header.Kind}) == providers.GroupReply {
		notes = append(notes, "상태·답 메시지라 요청이 함께 오지 않으면 처음 본 뒤 10초까지 모아서 알린다")
	}
	notification := leg(notified, strings.Join(notes, "; "),
		"알림을 보냈다고 추정하지 않는다. 기록은 이 버전부터 남고, 역할이 실행 중일 때만 생긴다. 지금 상태: "+statusCommands(p.Next, recipients))
	if errorSeen && len(notified) == 0 {
		notification.Status = "error"
	}
	report.Legs["notification"] = notification

	// 수신: drained receipts.
	var received []any
	for _, r := range recipients {
		for _, rc := range t.Receipts {
			if rc.Handle == r {
				received = append(received, map[string]any{"recipient": r, "at": rc.EmittedAt})
			}
		}
	}
	report.Legs["receipt"] = leg(received, "",
		"아직 받지 않았다: 받는 역할이 실행 중인지, 알림을 받는지 본다("+statusCommands(p.Next, recipients)+")")

	// 회신: messages that name it in refs, once per ID.
	var replies []any
	seen := map[string]bool{}
	sort.SliceStable(t.Replies, func(i, j int) bool { return t.Replies[i].Header.ID < t.Replies[j].Header.ID })
	for _, c := range t.Replies {
		if seen[c.Header.ID] {
			continue
		}
		seen[c.Header.ID] = true
		entry := map[string]any{"id": c.Header.ID, "from": c.Header.From, "to": c.Header.To,
			"kind": c.Header.Kind, "thread": c.Header.Thread, "created": c.Header.Created}
		if len(c.Header.Labels) > 0 {
			entry["labels"] = c.Header.Labels // settle markers and follow-up notices name the request too
		}
		if next, ok := c.Header.Context[work.SupersededByKey].(string); ok && next != "" {
			entry["superseded_by"] = next
		}
		if reason, ok := c.Header.Context[work.SettlementReasonKey].(string); ok && reason != "" {
			entry["reason"] = reason
		} else if contains(c.Header.Labels, work.DeviationLabel) && c.Header.Subject != "" {
			entry["reason"] = c.Header.Subject
		}
		replies = append(replies, entry)
	}
	report.Legs["reply"] = leg(replies, "", "회신이 아직 없다")

	if len(t.Errors) > 0 || errorSeen {
		report.Status = "partial"
	}
	for _, l := range report.Legs {
		if l.Status == "error" {
			report.Status = "partial"
		}
	}
	if report.Status == "partial" {
		report.Searched = searched(p, t)
	}
	return report
}

func copyEvidence(c mail.Copy) map[string]any {
	h := c.Header
	value := map[string]any{"handle": c.Handle, "where": c.Leaf, "from": h.From, "to": h.To, "thread": h.Thread,
		"kind": h.Kind, "created": h.Created}
	if h.Notify != "" {
		value["notify"] = h.Notify
	}
	return value
}

func printTrace(out io.Writer, r traceReport) {
	status := map[string]string{"found": "찾음", "partial": "일부 확인 못 함", "not_found": "찾지 못함"}[r.Status]
	fmt.Fprintf(out, "메시지 %s · %s\n", r.MessageID, status)
	for _, l := range legOrder {
		g := r.Legs[l.key]
		fmt.Fprintf(out, "  %s    %s\n", l.title, g.Status)
		for _, e := range g.Evidence {
			fmt.Fprintf(out, "          %s\n", evidenceLine(l.key, e.(map[string]any)))
		}
		if g.Detail != "" {
			fmt.Fprintf(out, "          %s\n", g.Detail)
		}
		if g.NextStep != "" {
			fmt.Fprintf(out, "          → %s\n", g.NextStep)
		}
	}
	if s := r.Searched; s != nil {
		fmt.Fprintf(out, "  찾아본 곳  %s\n", s.Root)
		fmt.Fprintf(out, "          메일함: %s\n", orNone(strings.Join(s.Mailboxes, ", ")))
		fmt.Fprintf(out, "          폴더:   %s\n", strings.Join(s.Folders, ", "))
	}
}

func orNone(s string) string {
	if s == "" {
		return "(없음)"
	}
	return s
}

func evidenceLine(key string, e map[string]any) string {
	switch key {
	case "message":
		parts := []string{fmt.Sprintf("%v → %v", e["from"], strings.Join(e["to"].([]string), ", "))}
		for _, key := range []string{"kind", "thread", "created"} {
			if v := fmt.Sprint(e[key]); v != "" {
				parts = append(parts, v)
			}
		}
		line := strings.Join(parts, " · ")
		if e["notify"] != nil {
			line += " · notify " + fmt.Sprint(e["notify"])
		}
		return line
	case "delivery":
		line := fmt.Sprintf("%v: %s", e["recipient"], map[string]string{"unread": "아직 받지 않음 (inbox/new)",
			"received": "받음 (inbox/cur)", "dlq": "읽을 수 없어 dlq로 옮김"}[e["state"].(string)])
		if e["error"] != nil {
			line += " · 헤더를 읽지 못함"
		}
		return line
	case "notification":
		line := fmt.Sprintf("%v: %v · %v pid %v · 실행 %v", e["recipient"], e["at"], e["provider"], e["pid"], e["nonce"])
		if e["re_ring"] == true {
			line += " · 받지 않아 다시 알림"
		}
		return line
	case "receipt":
		return fmt.Sprintf("%v: %v", e["recipient"], e["at"])
	case "reply":
		line := fmt.Sprintf("%v %v → %v · %v · %v", e["id"], e["from"], strings.Join(e["to"].([]string), ", "), e["kind"], e["created"])
		if labels, ok := e["labels"].([]string); ok {
			line += " · label " + strings.Join(labels, ", ")
		}
		if next, ok := e["superseded_by"].(string); ok {
			line += " · " + mail.ShortID(next) + "로 대체"
		}
		if reason, ok := e["reason"].(string); ok {
			line += " · 이유: " + reason
		}
		return line
	}
	return fmt.Sprint(e)
}

// statusCommands is `orai status <role>` for each recipient that is a role.
func statusCommands(next project.Next, recipients []string) string {
	var commands []string
	for _, r := range recipients {
		if r != config.UserHandle {
			commands = append(commands, next.Command("orai status "+r))
		}
	}
	if len(commands) == 0 {
		return next.Command("orai status")
	}
	return strings.Join(commands, ", ")
}
