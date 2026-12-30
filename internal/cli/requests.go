package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/work"
)

// remainingRows is how many requests and how many handoffs printRemaining shows.
const remainingRows = 3

// printRemaining ends an answer with what me still has: the requests received and open,
// and the works it left a handoff on. Answering one request closes it, and with no new
// message nothing else would bring back the work put aside for it (#193). The answer is
// already sent, so what cannot be read is said and is no failure.
func printRemaining(p *project.Project, root mail.Root, me string, out io.Writer) error {
	closed, err := work.LoadClosed(closedPath(p, me))
	var open []work.Request
	if err == nil {
		open, err = work.Open(root, me, false, work.Marks{Closed: closed})
	}
	var notes []work.Handoff
	if err == nil {
		notes, err = work.OpenHandoffs(root, me)
	}
	if err != nil {
		reason, _, _ := strings.Cut(err.Error(), "\n")
		_, err = fmt.Fprintf(out, "남은 일: 확인 못 함 (%s)\n", reason)
		return err
	}
	if len(open) == 0 && len(notes) == 0 {
		return nil
	}
	text := "남은 일:\n"
	for i, r := range open {
		if i == remainingRows {
			text += fmt.Sprintf("  외 %d건 → %s\n", len(open)-i, p.Next.Command("orai inbox --open"))
			break
		}
		text += fmt.Sprintf("  %s  %s  from %s  %s  %s%s\n", work.KindTitles[r.Kind], mail.ShortID(r.ID), r.With, r.Thread, r.Status, sinceText(r.Since, time.Now()))
	}
	for i, h := range notes {
		if i == remainingRows {
			text += fmt.Sprintf("  외 %d건 → %s\n", len(notes)-i, p.Next.Command("orai handoff --list"))
			break
		}
		text += fmt.Sprintf("  인계  %s  %s  %s\n      읽기: %s · 끝나면: %s\n", mail.ShortID(h.ID), workName(h.Work), h.Subject,
			p.Next.Command(handoffCommand("show", h.Work)), p.Next.Command(handoffCommand("close", h.Work)))
	}
	_, err = io.WriteString(out, text)
	return err
}

// manyOpen is the number of open requests from which the unanswered line suggests a
// bulk close.
const manyOpen = 10

// printUnanswered ends an inbox listing with the requests received and still open, by
// kind, so a request is not left behind once it has been read.
func printUnanswered(out io.Writer, p *project.Project, root mail.Root, me string) error {
	closed, err := work.LoadClosed(closedPath(p, me))
	if err != nil {
		return nil // a hint; reading the mailbox already succeeded
	}
	counts, err := work.Unanswered(root, me, closed)
	if err != nil || len(counts) == 0 {
		return nil
	}
	var parts []string
	for _, kind := range work.RequestKinds {
		if n := counts[kind]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, strings.ReplaceAll(kind, "_", " ")))
		}
	}
	total := 0
	for _, n := range counts {
		total += n
	}
	hint := p.Next.Command("orai inbox --open")
	if total >= manyOpen {
		// Many open requests usually mean old ones handled elsewhere and never closed.
		hint += "; close old ones handled elsewhere: " + p.Next.Command("orai inbox --close --before 14d --dry-run")
	}
	_, err = fmt.Fprintf(out, "unanswered: %s (%s)\n", strings.Join(parts, ", "), hint)
	return err
}

// closedPath is where this computer keeps the requests me marked handled: received
// ones, or with sent the ones me sent.
func closedPath(p *project.Project, me string, sent ...bool) string {
	name := me + ".json"
	if len(sent) > 0 && sent[0] {
		name = me + ".sent.json"
	}
	return filepath.Join(p.StateDir(), "open-requests", name)
}

// requestFilter narrows the open requests by kind, thread and when they were sent.
type requestFilter struct {
	kind, thread  string
	before, since time.Time
	stale         time.Duration
	now           time.Time
	limit         int
	any           bool // a condition (not --limit) was given
}

func parseRequestFilter(o options, now time.Time) (requestFilter, error) {
	f := requestFilter{kind: o.get("kind"), thread: o.get("thread"), now: now}
	if f.kind != "" && !contains(work.RequestKinds, f.kind) {
		return f, usagef("--kind here is one of: %s", strings.Join(work.RequestKinds, ", "))
	}
	var err error
	if v := o.get("before"); v != "" {
		if f.before, err = parseWhen(v, now); err != nil {
			return f, err
		}
	}
	if v := o.get("since"); v != "" {
		if f.since, err = parseWhen(v, now); err != nil {
			return f, err
		}
	}
	limit, has, err := o.intValue("limit")
	if err != nil {
		return f, err
	}
	if has && limit < 1 {
		return f, usagef("--limit must be positive")
	}
	f.limit = limit
	if v := o.get("stale"); v != "" {
		if f.stale, err = parseAge(v); err != nil {
			return f, err
		}
	}
	f.any = f.kind != "" || f.thread != "" || !f.before.IsZero() || !f.since.IsZero() || f.stale > 0
	return f, nil
}

// parseAge reads a length of time in days, hours or minutes: 3d, 12h, 30m.
func parseAge(v string) (time.Duration, error) {
	units := map[byte]time.Duration{'d': 24 * time.Hour, 'h': time.Hour, 'm': time.Minute}
	if len(v) >= 2 {
		if unit, ok := units[v[len(v)-1]]; ok {
			var n int
			if _, err := fmt.Sscanf(v[:len(v)-1], "%d", &n); err == nil && n > 0 && fmt.Sprint(n) == v[:len(v)-1] {
				return time.Duration(n) * unit, nil
			}
		}
	}
	return 0, usagef("%q is not a length of time such as 3d, 12h or 30m", v)
}

// parseWhen reads a date (2026-12-01, local midnight) or an age in days (14d: now
// minus 14 days).
func parseWhen(v string, now time.Time) (time.Time, error) {
	if days, ok := strings.CutSuffix(v, "d"); ok {
		var n int
		if _, err := fmt.Sscanf(days, "%d", &n); err == nil && n >= 0 && fmt.Sprint(n) == days {
			return now.AddDate(0, 0, -n), nil
		}
	}
	t, err := time.ParseInLocation("2006-01-02", v, time.Local)
	if err != nil {
		return time.Time{}, usagef("%q is not a date (2026-12-01) or an age in days (14d)", v)
	}
	return t, nil
}

func (f requestFilter) keep(r work.Request) bool {
	if (f.kind != "" && r.Kind != f.kind) || (f.thread != "" && r.Thread != f.thread) {
		return false
	}
	if f.stale > 0 {
		since, err := time.Parse(time.RFC3339Nano, r.Since)
		if err != nil || f.now.Sub(since) < f.stale {
			return false
		}
	}
	created, err := time.Parse(time.RFC3339Nano, r.Created)
	if err != nil {
		return f.before.IsZero() && f.since.IsZero()
	}
	return (f.before.IsZero() || created.Before(f.before)) && (f.since.IsZero() || !created.Before(f.since))
}

func (f requestFilter) apply(open []work.Request) []work.Request {
	kept := []work.Request{}
	for _, r := range open {
		if f.keep(r) {
			kept = append(kept, r)
		}
	}
	if f.limit > 0 && len(kept) > f.limit {
		kept = kept[:f.limit] // longest waiting first
	}
	return kept
}

// requestLine is one open request in text; its state ends with how long it has waited.
func requestLine(r work.Request) string {
	who := "from " + r.With
	if r.Direction == "sent" {
		who = "to " + r.With
	}
	line := fmt.Sprintf("%s  %s  %s  %s  %s", mail.ShortID(r.ID), who, r.Kind, r.Thread, r.Created)
	if r.Subject != "" {
		line += "  " + r.Subject
	}
	status := r.Status
	if since, err := time.Parse(time.RFC3339Nano, r.Since); err == nil {
		status += " · " + work.FormatAge(time.Since(since))
	}
	return fmt.Sprintf("%s  [%s]", line, status)
}

// runSettle sends the requester's settled-through markers: one per (thread, recipient)
// of the open requests me sent before --before (AMQ thread settle). --dry-run shows them.
func runSettle(p *project.Project, root mail.Root, me string, o options, stdout io.Writer) (int, error) {
	if o.has("superseded-by") || o.has("reason") {
		return runSupersede(p, root, me, o, stdout)
	}
	if o.flag("why") {
		return exitUsage, usagef("--why goes with --open, or with --close --dry-run")
	}
	if len(o.args) > 0 || o.flag("open") || o.flag("close") || o.flag("sent") || o.has("kind") || o.has("since") || o.has("stale") || o.has("limit") {
		return exitUsage, usagef("usage: orai inbox --settle --before <date|14d> [--to <role>] [--thread T] [--dry-run] [--json]")
	}
	if !o.has("before") {
		return exitUsage, usagef("--settle needs --before <date|14d>: the requests sent before it are settled")
	}
	before, err := parseWhen(o.get("before"), time.Now())
	if err != nil {
		return exitUsage, err
	}
	if to := o.get("to"); to != "" {
		if err := knownHandle(p, to); err != nil {
			return exitUsage, err
		}
	}
	closed, err := work.LoadClosed(closedPath(p, me, true))
	if err != nil {
		return 1, err
	}
	undelivered, err := work.LoadUndelivered(undeliveredPath(p, me))
	if err != nil {
		return 1, err
	}
	plan, kept, err := work.SettlePlanKept(root, me, before, o.get("to"), o.get("thread"), work.Marks{Closed: closed, Undelivered: undelivered})
	if err != nil {
		return 1, err
	}
	if len(kept) > 0 && !o.flag("json") {
		defer fmt.Fprintf(stdout, "left %d pinned, standing-order or handoff request(s) open: %s\n", len(kept), shortIDs(kept))
	}
	requests := 0
	for _, g := range plan {
		requests += len(g.IDs)
	}
	if o.flag("dry-run") {
		if o.flag("json") {
			return 0, printJSON(stdout, plan)
		}
		for _, g := range plan {
			fmt.Fprintf(stdout, "%s  %s  %d request(s) through %s\n", g.To, g.Thread, len(g.IDs), mail.ShortID(g.Anchor))
		}
		_, err := fmt.Fprintf(stdout, "would send %d marker(s) settling %d request(s); nothing sent (run again without --dry-run)\n", len(plan), requests)
		return 0, err
	}
	var results []mail.SendResult
	for _, g := range plan {
		sent, err := work.Settle(root, me, g)
		if err != nil {
			return 1, retiredErr(p, fmt.Errorf("settle %s on %s: %w (%d marker(s) sent before)", g.To, g.Thread, err, len(results)))
		}
		results = append(results, sent)
	}
	if o.flag("json") {
		return 0, printJSON(stdout, results)
	}
	_, err = fmt.Fprintf(stdout, "sent %d marker(s) settling %d request(s); the recipients are not woken\n", len(results), requests)
	return 0, err
}

// runOpen prints the open requests (--open, with --sent the ones me sent), or marks
// requests handled on this computer (--close): the IDs given, or every open request the
// conditions select (--dry-run shows them and changes nothing).
func runOpen(p *project.Project, root mail.Root, me string, o options, stdout io.Writer) (int, error) {
	sent := o.flag("sent")
	filter, err := parseRequestFilter(o, time.Now())
	if err != nil {
		return exitUsage, err
	}
	path := closedPath(p, me, sent)
	closed, err := work.LoadClosed(path)
	if err != nil {
		return 1, err
	}
	marks := work.Marks{Closed: closed}
	if sent {
		if marks.Undelivered, err = work.LoadUndelivered(undeliveredPath(p, me)); err != nil {
			return 1, err
		}
	}
	if o.flag("close") {
		return closeRequests(root, me, sent, filter, marks, path, o, stdout)
	}
	open, err := work.Open(root, me, sent, marks)
	if err != nil {
		return 1, err
	}
	open = filter.apply(open)
	if o.flag("why") {
		explained, err := work.Explain(root, me, open)
		if err != nil {
			return 1, err
		}
		if o.flag("json") {
			return 0, printJSON(stdout, explained)
		}
		if len(explained) == 0 {
			_, err := fmt.Fprintln(stdout, "no open request")
			return 0, err
		}
		for _, e := range explained {
			printExplained(stdout, e)
		}
		return 0, nil
	}
	if o.flag("json") {
		return 0, printJSON(stdout, open)
	}
	if len(open) == 0 {
		what := "received request is open"
		if sent {
			what = "request you sent is open"
		}
		if filter.any {
			what += " that matches"
		}
		_, err := fmt.Fprintf(stdout, "no %s\n", what)
		return 0, err
	}
	for _, r := range open {
		if _, err := fmt.Fprintln(stdout, requestLine(r)); err != nil {
			return 1, err
		}
	}
	_, err = fmt.Fprintln(stdout, "read one again: "+p.Next.Command("orai inbox <ID> --again"))
	return 0, err
}

// closeRequests marks requests handled on this computer only; no message is sent.
func closeRequests(root mail.Root, me string, sent bool, filter requestFilter, marks work.Marks, path string, o options, stdout io.Writer) (int, error) {
	var ids, kept []string
	var lines []string
	defer func() {
		if len(kept) > 0 {
			fmt.Fprintf(stdout, "left %d pinned, standing-order or handoff request(s) open: %s (close one by its ID if it is really done)\n",
				len(kept), shortIDs(kept))
		}
	}()
	switch {
	case len(o.args) > 0 && (filter.any || filter.limit > 0):
		return exitUsage, usagef("--close takes IDs or conditions (--before, --since, --kind, --thread), not both")
	case len(o.args) > 0:
		for _, id := range o.args {
			full, err := request(root, me, id, sent)
			if err != nil {
				return 1, err
			}
			ids = append(ids, full)
		}
	case filter.any:
		open, err := work.Open(root, me, sent, marks)
		if err != nil {
			return 1, err
		}
		var chosen []work.Request
		for _, r := range filter.apply(open) {
			if work.Kept(r.Labels) {
				kept = append(kept, r.ID)
				continue
			}
			chosen = append(chosen, r)
			ids = append(ids, r.ID)
			lines = append(lines, requestLine(r))
		}
		if o.flag("why") && o.flag("dry-run") {
			explained, err := work.Explain(root, me, chosen)
			if err != nil {
				return 1, err
			}
			lines = nil
			for _, e := range explained {
				var b strings.Builder
				printExplained(&b, e)
				lines = append(lines, strings.TrimRight(b.String(), "\n"))
			}
		}
	default:
		return exitUsage, usagef("--close needs request IDs or a condition: --before <date|14d>, --since, --kind, --thread (preview with --dry-run)")
	}
	if o.flag("dry-run") {
		for _, l := range lines {
			fmt.Fprintln(stdout, l)
		}
		if len(lines) == 0 {
			for _, id := range ids {
				fmt.Fprintln(stdout, mail.ShortID(id))
			}
		}
		_, err := fmt.Fprintf(stdout, "would close %d request(s) on this computer; nothing changed (run again without --dry-run)\n", len(ids))
		return 0, err
	}
	n, err := work.MarkClosedAll(path, ids, time.Now())
	if err != nil {
		return 1, err
	}
	if len(ids) == 1 {
		_, err = fmt.Fprintf(stdout, "closed %s on this computer (no message was sent)\n", mail.ShortID(ids[0]))
		return 0, err
	}
	_, err = fmt.Fprintf(stdout, "closed %d request(s) on this computer (%d already closed; no message was sent)\n", n, len(ids)-n)
	return 0, err
}

// request resolves id (short or full) to a request me received, or with sent one me sent.
func request(root mail.Root, me, id string, sent bool) (string, error) {
	if !sent {
		return receivedRequest(root, me, id)
	}
	_, outgoing, err := root.Mailbox(me)
	if err != nil {
		return "", err
	}
	var found []string
	for _, m := range outgoing {
		h := m.Header
		if (h.ID == id || mail.ShortID(h.ID) == id) && work.IsRequest(h) {
			found = append(found, h.ID)
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("no request %s among the ones you sent (question, decision, todo, review_request)", id)
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%s matches %d requests you sent; give the full ID", id, len(found))
}

// receivedRequest resolves id (short or full) to a request me received.
func receivedRequest(root mail.Root, me, id string) (string, error) {
	msg, err := root.Original(me, id)
	if err != nil {
		return "", fmt.Errorf("no message %s in your inbox: %w", id, err)
	}
	h := msg.Header
	if h.From == me || !work.IsRequest(h) {
		return "", usagef("message %s is not a request you received (question, decision, todo, review_request)", id)
	}
	return h.ID, nil
}

func shortIDs(ids []string) string {
	short := make([]string, len(ids))
	for i, id := range ids {
		short[i] = mail.ShortID(id)
	}
	return strings.Join(short, ", ")
}

// printExplained is a request line followed by its evidence (messages whose refs name
// it) and, marked as reference, the rest of its thread after it.
func printExplained(out io.Writer, e work.Explained) {
	fmt.Fprintln(out, requestLine(e.Request))
	if len(e.Evidence) == 0 {
		fmt.Fprintln(out, "    근거  없음 (이 요청을 refs로 가리키는 메시지가 없다)")
	}
	for _, t := range e.Evidence {
		fmt.Fprintf(out, "    근거  %s\n", trailLine(t))
	}
	for _, t := range e.Related {
		fmt.Fprintf(out, "    참고  %s (같은 thread, 이 요청을 가리키지 않음)\n", trailLine(t))
	}
}

func trailLine(t work.Trail) string {
	line := fmt.Sprintf("%s %s → %s · %s · %s", mail.ShortID(t.ID), t.From, strings.Join(t.To, ", "), t.Kind, t.Created)
	if len(t.Labels) > 0 {
		line += " · label " + strings.Join(t.Labels, ", ")
	}
	if t.State != "" {
		line += " · " + t.State
	}
	if t.SupersededBy != "" {
		line += " · " + mail.ShortID(t.SupersededBy) + "로 대체"
	}
	if t.Reason != "" {
		line += " · 이유: " + t.Reason
	}
	return line
}

// runSupersede replaces one open request me sent by a newer one (AMQ thread settle
// --superseded-by): a passive settled-through marker carrying the successor and reason.
func runSupersede(p *project.Project, root mail.Root, me string, o options, stdout io.Writer) (int, error) {
	if len(o.args) != 1 || !o.has("superseded-by") || strings.TrimSpace(o.get("reason")) == "" ||
		o.has("before") || o.has("to") || o.has("thread") || o.flag("why") {
		return exitUsage, usagef("usage: orai inbox --settle <old-ID> --superseded-by <new-ID> --reason <why> [--dry-run] [--json]")
	}
	oldID, err := request(root, me, o.args[0], true)
	if err != nil {
		return 1, err
	}
	newID, err := request(root, me, o.get("superseded-by"), true)
	if err != nil {
		return 1, err
	}
	closed, err := work.LoadClosed(closedPath(p, me, true))
	if err != nil {
		return 1, err
	}
	undelivered, err := work.LoadUndelivered(undeliveredPath(p, me))
	if err != nil {
		return 1, err
	}
	plan, err := work.PlanSupersede(root, me, oldID, newID, o.get("reason"), work.Marks{Closed: closed, Undelivered: undelivered})
	var usage *work.UsageError
	if errors.As(err, &usage) {
		return exitUsage, usagef("%s", usage.Error())
	}
	if err != nil {
		return 1, err
	}
	if o.flag("dry-run") {
		if o.flag("json") {
			return 0, printJSON(stdout, plan)
		}
		_, err := fmt.Fprintf(stdout, "would settle %s for %s as superseded by %s (%s); nothing sent (run again without --dry-run)\n",
			mail.ShortID(plan.Old), strings.Join(plan.To, ", "), mail.ShortID(plan.New), plan.Reason)
		return 0, err
	}
	sent, err := work.Supersede(root, me, plan)
	if err != nil {
		return 1, retiredErr(p, err)
	}
	if o.flag("json") {
		return 0, printJSON(stdout, sent)
	}
	_, err = fmt.Fprintf(stdout, "settled %s as superseded by %s (marker %s to %s; they are not woken)\n",
		mail.ShortID(plan.Old), mail.ShortID(plan.New), mail.ShortID(sent.ID), strings.Join(plan.To, ", "))
	return 0, err
}
