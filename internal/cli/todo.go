package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/docowners"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/work"
)

const todoHelp = `usage: orai todo <role|user>[,<role>...] <change>[:<task>] [BODY | --body TEXT | --file PATH] [--follow-up D]
       orai todo <role|user>[,<role>...] --name <short name> (BODY | --body TEXT | --file PATH) [--follow-up D]
       orai todo accept|reject|block|done <ID> [BODY | --body TEXT | --file PATH]
       orai todo list [--all] [--json]
       orai todo --batch <file|-> [--json]

Hand work over and answer it; Orai writes the format (kind todo, the thread, the first
line, the state line), you write only the content.

  <role> <change>[:<task>]   hand over a change of this worktree (openspec/changes/<change>),
                        or one task of it by its tasks.md number (add-x:1.2). The body,
                        optional, says which scenarios to satisfy
  <role> --name N       hand over work without a change; the body gives the completion
                        conditions (thread todo/N)
  a,b <change>          one todo to several roles; it closes when each of them has
                        closed it (orai inbox --open --sent shows each one's state). If
                        only some got it, the result says who did not (delivery) and
                        the exit code is 1; nothing is sent again
  accept <ID>           take a received todo (body optional)
  reject <ID>           refuse it; the body says why
  block <ID>            say you are stuck; the body says what you need
  done <ID>             report it finished; the body is the report
  --follow-up D         with one recipient: if the todo is still open after D (3d, 12h,
                        30m), a notice labelled follow-up lands in your own inbox and
                        wakes you once; closing it first cancels the notice
  list [--all]          open todos in your own mailbox, received and sent, with their
                        latest state (대기 until answered); --all adds closed ones: done,
                        refused, 대체됨 → <new ID> (inbox --settle --superseded-by),
                        정리됨 (--settle), 닫음 (--close). Only todos in the format above are tracked (not older or
                        free-form ones). Reads only your mailbox

  --batch FILE|-         hand over several todos at once from a JSON array, such as
                        [{"to":"engineer","change":"add-x","task":"1.1"},
                         {"to":"reviewer","name":"check-a","body":"..."}]
                        (keys: to, which may be a,b; change and task, or name; body or
                        file). Every item is checked first and nothing is sent if one is
                        wrong (exit 2). A recipient who already got the todo from you
                        (same thread and first line) is not sent it again, and an item
                        all its recipients got is skipped with its earlier ID, so
                        running a list again sends only what failed. One line per item:
                        sent|skipped|failed|partial (some recipients did not get it)

After done, reject, block and a verdict (orai review), the requests still open for you and
your open handoffs follow (3 of each, oldest first), so work put aside is not forgotten.
After done, documents this work left unchecked are named too (see ` + "`" + `orai review --help` + "`" + `).
BODY - reads the body from stdin (a quoted heredoc). Outside a role session add --as user.
The answers are status messages whose second line
is 상태: 수락|반려|막힘|완료. ` + "`orai send --kind todo`" + ` still works, and is the way to
reach a role named like an action here (list, accept, reject, block, done).
`

var todoAnswers = map[string]bool{"accept": true, "reject": true, "block": true, "done": true}

func runTodo(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "as": true, "json": false, "body": true, "file": true, "name": true, "job": true, "all": false, "batch": true, "follow-up": true})
	if err != nil {
		return exitUsage, err
	}
	if o.has("batch") {
		if len(o.args) > 0 || o.has("body") || o.has("file") || o.has("name") || o.has("job") || o.flag("all") || o.has("follow-up") {
			return exitUsage, usagef("usage: orai todo --batch <file|-> [--json]")
		}
		return runTodoBatch(o, stdin, stdout)
	}
	if len(o.args) == 0 {
		fmt.Fprint(stdout, todoHelp)
		return exitUsage, nil
	}
	p, me, code, err := mailIdentity(o, true)
	if err != nil {
		return code, err
	}
	root := mail.Root(p.MailRoot())
	action := o.args[0]
	switch {
	case action == "list":
		if len(o.args) != 1 || o.has("name") || o.has("body") || o.has("file") || o.has("job") || o.has("follow-up") {
			return exitUsage, usagef("usage: orai todo list [--json]")
		}
		marks, err := todoMarks(p, me)
		if err != nil {
			return 1, err
		}
		items, err := work.List(root, me, o.flag("all"), marks)
		if err != nil {
			return 1, err
		}
		if o.flag("json") {
			return 0, printJSON(stdout, items)
		}
		if len(items) == 0 {
			fmt.Fprintln(stdout, "no open todos in your mailbox (--all includes closed ones)")
			return 0, nil
		}
		for _, it := range items {
			arrow := "from " + it.With
			if it.Direction == "sent" {
				arrow = "to " + it.With
			}
			state := it.State
			if it.SupersededBy != "" {
				state += " → " + it.SupersededBy
			}
			fmt.Fprintf(stdout, "%s  %-8s %-4s %s  %s\n", it.ID, it.Direction, state, arrow, it.Line)
		}
		return 0, nil
	case todoAnswers[action]:
		if len(o.args) < 2 || o.has("name") || o.has("follow-up") {
			return exitUsage, usagef("usage: orai todo %s <ID> [BODY | --body TEXT | --file PATH] (--follow-up goes with handing over)", action)
		}
		body, err := workBody(o, 2, stdin, work.NeedsBody(action))
		if err != nil {
			return workErr(p, err)
		}
		if o.has("job") && action != "done" {
			return exitUsage, usagef("--job goes with `orai todo done`")
		}
		cites, err := jobCites(p, o)
		if err != nil {
			return workErr(p, err)
		}
		result, err := work.Answer(root, me, o.args[1], action, body, cites...)
		if err != nil {
			return workErr(p, err)
		}
		var docs []string
		if action == "done" {
			docs = docowners.InThisWork(p, callerFolder(p))
		}
		if o.flag("json") {
			return 0, printJSON(stdout, withDocs{result, docs})
		}
		if err := printSent(p, stdout, "replied", result, ""); err != nil || action == "accept" {
			return 0, err
		}
		if err := printDocs(p, stdout, docs); err != nil {
			return 0, err
		}
		return 0, printRemaining(p, root, me, stdout)
	}
	// Handing over: <role>[,<role>...] <change>[:<task>] or <role> --name N.
	if o.has("job") {
		return exitUsage, usagef("--job goes with `orai todo done`")
	}
	targets, err := recipients(p, action)
	if err != nil {
		return exitUsage, err
	}
	followUp, err := followUpOption(o, len(targets))
	if err != nil {
		return exitUsage, err
	}
	var ref work.Ref
	lead := 2
	if o.has("name") {
		ref, err = work.NameRef(o.get("name"))
		lead = 1
	} else if len(o.args) < 2 {
		return exitUsage, usagef("usage: orai todo <role|user> <change>[:<task>] (or --name <short name>)")
	} else {
		ref, err = work.ParseRef(o.args[1])
	}
	if err != nil {
		return workErr(p, err)
	}
	if ref.Change != "" {
		worktree, err := callerWorktree(p)
		if err != nil {
			return exitUsage, err
		}
		if err := work.CheckChange(worktree, ref.Change); err != nil {
			return workErr(p, err)
		}
	}
	body, err := workBody(o, lead, stdin, ref.Name != "")
	if err != nil {
		return workErr(p, err)
	}
	result, err := work.Assign(root, me, targets, ref, body)
	var partial *mail.PartialDeliveryError
	if err != nil && !errors.As(err, &partial) {
		return workErr(p, err)
	}
	armFollowUp(root, me, result, err, "todo", followUp, stdout)
	return sentOutcome(p, me, result, err, o.flag("json"), stdout, "sent", "todo")
}

// followUpOption reads --follow-up: a length of time, for a request to one recipient.
func followUpOption(o options, recipients int) (time.Duration, error) {
	if !o.has("follow-up") {
		return 0, nil
	}
	after, err := parseAge(o.get("follow-up"))
	if err != nil {
		return 0, err
	}
	if recipients != 1 {
		return 0, usagef("--follow-up needs exactly one recipient (got %d)", recipients)
	}
	return after, nil
}

// armFollowUp writes the timer of a delivered request; a timer that cannot be written
// is reported, the request is sent either way.
func armFollowUp(root mail.Root, me string, result mail.SendResult, sendErr error, kind string, after time.Duration, stdout io.Writer) {
	if after == 0 || sendErr != nil {
		return
	}
	if err := work.ArmFollowUp(root, me, result, kind, after); err != nil {
		fmt.Fprintf(os.Stderr, "orai: note: the request was sent, but its follow-up was not set: %v\n", err)
	}
}

// sentOutcome prints what a send did. A partial delivery (some recipients got it) is
// printed with who did and who did not, recorded for the open-request list, and ends
// with exit code 1; nothing is sent again.
func sentOutcome(p *project.Project, me string, result mail.SendResult, err error, asJSON bool, stdout io.Writer, verb, kind string) (int, error) {
	var partial *mail.PartialDeliveryError
	if err != nil && !errors.As(err, &partial) {
		return 1, retiredErr(p, err)
	}
	code := 0
	var recErr error
	if partial != nil {
		code = 1
		recErr = work.RecordUndelivered(undeliveredPath(p, me), result.ID, result.Delivery.Undelivered())
	}
	if asJSON {
		return code, printJSON(stdout, result)
	}
	if recErr != nil {
		fmt.Fprintf(stdout, "note: could not record the recipients that did not get it: %v\n", recErr)
	}
	if partial == nil {
		return 0, printSent(p, stdout, verb, result, kind)
	}
	d := result.Delivery
	missing := result.Delivery.Undelivered()
	fmt.Fprintf(stdout, "partly %s %s (thread %s): delivered to %s, not to %s (%s)\n", verb, result.ID, result.Thread,
		strings.Join(d.Delivered, ", "), strings.Join(missing, ", "), d.Error)
	_, err = fmt.Fprintf(stdout, "nothing is sent again; send to %s once the problem is fixed (`%s` sends a todo only to who did not get it)\n", strings.Join(missing, ","), p.Next.Command("orai todo --batch"))
	return code, err
}

// todoMarks is what this computer knows of me's todos, received and sent.
func todoMarks(p *project.Project, me string) (work.Marks, error) {
	marks := work.Marks{Closed: map[string]bool{}}
	for _, sent := range []bool{false, true} {
		closed, err := work.LoadClosed(closedPath(p, me, sent))
		if err != nil {
			return marks, err
		}
		maps.Copy(marks.Closed, closed)
	}
	var err error
	marks.Undelivered, err = work.LoadUndelivered(undeliveredPath(p, me))
	return marks, err
}

// undeliveredPath is where this computer keeps the recipients partial deliveries of
// me's messages missed.
func undeliveredPath(p *project.Project, me string) string {
	return filepath.Join(p.StateDir(), "open-requests", me+".undelivered.json")
}

// runTodoBatch hands over several todos from a JSON array (a file, or - for stdin).
// Every item is checked before any is sent; an item already sent (same recipient,
// thread and first line) is skipped; a failed delivery does not stop the rest.
func runTodoBatch(o options, stdin io.Reader, stdout io.Writer) (int, error) {
	p, me, code, err := mailIdentity(o, true)
	if err != nil {
		return code, err
	}
	var data []byte
	if source := o.get("batch"); source == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(source)
	}
	if err != nil {
		return 1, err
	}
	items, err := work.ParseBatch(data)
	if err != nil {
		return workErr(p, err)
	}
	type planned struct {
		ref  work.Ref
		body string
		to   []string
	}
	plans := make([]planned, len(items))
	var problems []string
	worktree := ""
	for i, item := range items {
		fail := func(err error) { problems = append(problems, fmt.Sprintf("item %d: %v", i+1, err)) }
		to, err := recipients(p, item.To)
		if err != nil {
			fail(err)
			continue
		}
		ref, err := item.Ref()
		if err != nil {
			fail(err)
			continue
		}
		if ref.Change != "" {
			if worktree == "" {
				if worktree, err = callerWorktree(p); err != nil {
					return exitUsage, err
				}
			}
			if err := work.CheckChange(worktree, ref.Change); err != nil {
				fail(err)
				continue
			}
		}
		body := item.Body
		if item.File != "" {
			if item.Body != "" {
				fail(errors.New("give body or file, not both"))
				continue
			}
			text, err := os.ReadFile(item.File)
			if err != nil {
				fail(err)
				continue
			}
			body = string(text)
		}
		if ref.Name != "" && strings.TrimSpace(body) == "" {
			fail(errors.New("a todo without a change needs its completion conditions as the body"))
			continue
		}
		plans[i] = planned{ref, body, to}
	}
	if len(problems) > 0 {
		return exitUsage, usagef("nothing was sent:\n  %s", strings.Join(problems, "\n  "))
	}
	root := mail.Root(p.MailRoot())
	undelivered, err := work.LoadUndelivered(undeliveredPath(p, me))
	if err != nil {
		return 1, err
	}
	already, err := work.SentTodos(root, me, undelivered)
	if err != nil {
		return 1, err
	}
	results := make([]work.BatchResult, len(items))
	status := 0
	for i := range items {
		ref := plans[i].ref
		// Only the recipients that have not got this todo yet.
		var remaining []string
		earlier := ""
		for _, to := range plans[i].to {
			if id, sent := already[work.TodoKey(to, ref.Thread(), ref.FirstLine())]; sent {
				earlier = id
			} else {
				remaining = append(remaining, to)
			}
		}
		r := work.BatchResult{Item: i + 1, To: strings.Join(plans[i].to, ","), Thread: ref.Thread()}
		var partial *mail.PartialDeliveryError
		if len(remaining) == 0 {
			r.Result, r.ID = "skipped", earlier
		} else if sent, err := work.Assign(root, me, remaining, ref, plans[i].body); err != nil && !errors.As(err, &partial) {
			r.To, r.Result, r.Reason, status = strings.Join(remaining, ","), "failed", retiredErr(p, err).Error(), 1
		} else {
			r.To, r.ID = strings.Join(remaining, ","), sent.ID
			r.Result = "sent"
			got := remaining
			if partial != nil {
				r.Result, r.Reason, r.Delivery, status, got = "partial", partial.Error(), sent.Delivery, 1, sent.Delivery.Delivered
				if err := work.RecordUndelivered(undeliveredPath(p, me), sent.ID, sent.Delivery.Undelivered()); err != nil {
					r.Reason += "; not recorded: " + err.Error()
				}
			}
			for _, to := range got {
				already[work.TodoKey(to, ref.Thread(), ref.FirstLine())] = sent.ID
			}
		}
		results[i] = r
	}
	if o.flag("json") {
		return status, printJSON(stdout, results)
	}
	for _, r := range results {
		detail := r.Reason
		if detail == "" {
			detail = mail.ShortID(r.ID)
		}
		fmt.Fprintf(stdout, "%-7s  %s  %s  %s\n", r.Result, r.To, r.Thread, detail)
	}
	return status, nil
}
