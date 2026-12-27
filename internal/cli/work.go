package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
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
BODY - reads the body from stdin (a quoted heredoc). Outside a role session add --as user.
The answers are status messages whose second line
is 상태: 수락|반려|막힘|완료. ` + "`orai send --kind todo`" + ` still works, and is the way to
reach a role named like an action here (list, accept, reject, block, done).
`

const reviewHelp = `usage: orai review <role|user> <change> [BODY | --body TEXT | --file PATH] [--commit REV] [--again <ID>] [--follow-up D]
       orai review <role|user> <change> --target <URL|path> [--revision R] [BODY ...] [--again <ID>] [--follow-up D]
       orai review <role|user> --name <short name> --target <URL|path> [--revision R] [BODY ...] [--again <ID>]
       orai review approve|changes <ID> [BODY | --body TEXT | --file PATH]

Ask for a review of committed work, or of something outside this worktree, and give the
verdict; Orai writes the format.

  <role> <change>       ask for a review of this worktree's HEAD (named in the first
                        line, change: <change> commit: <SHA>). Refused while the worktree
                        has uncommitted changes
  --commit REV          review that commit instead of HEAD (a SHA, branch or tag, written as
                        its SHA). The change must be in that commit; uncommitted changes
                        here do not matter
  --target T            review something else: an issue, a design, a build (a URL or a
                        path, without spaces; first line change: <change> target: <T>).
                        Not checked. The reviewer must be able to open it
  --revision R          the target's revision (rev: <R>), so a later round is told apart
  --name N              a --target without a change (thread review/N, first line
                        review: <N> target: <T>)
  --again <ID>          a new round: names the verdict you received and addressed
  --follow-up D         if no verdict came after D (3d, 12h, 30m), a notice wakes you once
  approve <ID>          approve a received review request (body optional)
  changes <ID>          ask for changes; the body says what must change

BODY - reads the body from stdin (a quoted heredoc). Outside a role session add --as user.
Verdicts are review_response messages whose second
line is 판정: 승인|수정 요청. A role named approve or changes is reached with
` + "`orai send --kind review_request`" + `.
`

var todoAnswers = map[string]bool{"accept": true, "reject": true, "block": true, "done": true}
var reviewVerdicts = map[string]bool{"approve": true, "changes": true}

// workBody reads the body given after the leading arguments: a positional argument
// (`-` is stdin, whatever readStdin says), --body or --file, or piped stdin when the
// answer needs a body. Whether an empty body
// is acceptable is the work package's call.
func workBody(o options, lead int, stdin io.Reader, readStdin bool) (string, error) {
	if len(o.args) > lead+1 {
		return "", usagef("too many arguments; quote the body or use --body or --file")
	}
	positional := len(o.args) == lead+1
	given := 0
	for _, g := range []bool{positional, o.has("body"), o.has("file")} {
		if g {
			given++
		}
	}
	switch {
	case given > 1:
		return "", usagef("give the body once: as an argument, --body, or --file")
	case positional && o.args[lead] == "-": // stdin, as in `todo --batch -` (#179)
		if isTerminal(stdin) {
			return "", errors.New("- reads the body from stdin, which is a terminal here; pipe it or use --body or --file")
		}
		data, err := io.ReadAll(stdin)
		return string(data), err
	case positional:
		return o.args[lead], nil
	case o.has("body"):
		return o.get("body"), nil
	case o.has("file"):
		data, err := os.ReadFile(o.get("file"))
		return string(data), err
	case readStdin && !isTerminal(stdin):
		data, err := io.ReadAll(stdin)
		return string(data), err
	}
	return "", nil
}

func workErr(p *project.Project, err error) (int, error) {
	var usage *work.UsageError
	if errors.As(err, &usage) {
		return exitUsage, usagef("%s", usage.Error())
	}
	return 1, retiredErr(p, err)
}

// retiredErr adds what became of a renamed or removed role to a send that failed for
// want of its mailbox (a reply to a message from the old name), so the sender knows
// whom to send to instead.
func retiredErr(p *project.Project, err error) error {
	var unknown *mail.UnknownMailboxError
	if p == nil || !errors.As(err, &unknown) {
		return err
	}
	var hints []string
	for _, handle := range unknown.Handles {
		if hint := runtime.RetiredHint(p, handle); hint != "" {
			hints = append(hints, hint)
		}
	}
	if len(hints) == 0 {
		return err
	}
	return fmt.Errorf("%w; %s", err, strings.Join(hints, "; "))
}

func knownHandle(p *project.Project, target string) error {
	handles := p.Config.Handles()
	for _, h := range handles {
		if h == target {
			return nil
		}
	}
	if hint := runtime.RetiredHint(p, target); hint != "" {
		return usagef("unknown recipient %q: %s", target, hint)
	}
	return usagef("unknown recipient %q; choose from %s", target, strings.Join(handles, ", "))
}

// callerWorktree is the worktree the command runs in: where the change and the commit
// are read. It must belong to the project; outside Git it is the project folder.
func callerWorktree(p *project.Project) (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	if located, err := project.Locate(cwd); err != nil || located != p.Root {
		return "", usagef("run this in the project %s or one of its worktrees (now in %s)", p.Root, cwd)
	}
	if top := project.WorktreeRoot(cwd); top != "" {
		return top, nil
	}
	return p.Root, nil
}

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
		if o.flag("json") {
			return 0, printJSON(stdout, result)
		}
		if err := printSent(p, stdout, "replied", result, ""); err != nil || action == "accept" {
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
	_, err = fmt.Fprintf(stdout, "nothing is sent again; send to %s once the problem is fixed (`orai todo --batch` sends a todo only to who did not get it)\n", strings.Join(missing, ","))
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

func runReview(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "as": true, "json": false, "body": true, "file": true, "again": true, "job": true, "follow-up": true,
		"commit": true, "target": true, "revision": true, "name": true})
	if err != nil {
		return exitUsage, err
	}
	if len(o.args) == 0 {
		fmt.Fprint(stdout, reviewHelp)
		return exitUsage, nil
	}
	p, me, code, err := mailIdentity(o, true)
	if err != nil {
		return code, err
	}
	root := mail.Root(p.MailRoot())
	action := o.args[0]
	if reviewVerdicts[action] {
		if len(o.args) < 2 || slices.ContainsFunc([]string{"again", "follow-up", "commit", "target", "revision", "name"}, o.has) {
			return exitUsage, usagef("usage: orai review %s <ID> [BODY | --body TEXT | --file PATH]", action)
		}
		body, err := workBody(o, 2, stdin, work.NeedsBody(action))
		if err != nil {
			return workErr(p, err)
		}
		cites, err := jobCites(p, o)
		if err != nil {
			return workErr(p, err)
		}
		result, err := work.Judge(root, me, o.args[1], action, body, cites...)
		if err != nil {
			return workErr(p, err)
		}
		if o.flag("json") {
			return 0, printJSON(stdout, result)
		}
		if err := printSent(p, stdout, "replied", result, ""); err != nil {
			return 0, err
		}
		return 0, printRemaining(p, root, me, stdout)
	}
	if err := knownHandle(p, action); err != nil {
		return exitUsage, err
	}
	for _, name := range []string{"commit", "target", "revision", "name"} {
		if o.has(name) && strings.TrimSpace(o.get(name)) == "" {
			return exitUsage, usagef("--%s is empty", name) // never read as HEAD
		}
	}
	of := work.Subject{Commit: o.get("commit"), Target: o.get("target"), Revision: o.get("revision")}
	lead := 2
	if o.has("name") {
		ref, err := work.NameRef(o.get("name"))
		if err != nil {
			return workErr(p, err)
		}
		of.Name, lead = ref.Name, 1
	} else {
		if len(o.args) < 2 {
			return exitUsage, usagef("usage: orai review <role|user> <change> [BODY] [--commit <rev> | --target <URL or path> [--revision <rev>]] [--again <ID>]\n(without a change: --target ... --name <short name>)")
		}
		ref, err := work.ParseRef(o.args[1])
		if err != nil || ref.Task != "" {
			return exitUsage, usagef("usage: orai review <role|user> <change> (a change name, without a task)")
		}
		of.Change = ref.Change
	}
	worktree := ""
	if of.Target == "" {
		if worktree, err = callerWorktree(p); err != nil {
			return exitUsage, err
		}
	}
	body, err := workBody(o, lead, stdin, false)
	if err != nil {
		return workErr(p, err)
	}
	cites, err := jobCites(p, o)
	if err != nil {
		return workErr(p, err)
	}
	followUp, err := followUpOption(o, 1)
	if err != nil {
		return exitUsage, err
	}
	result, err := work.RequestReview(root, me, action, worktree, of, o.get("again"), body, cites...)
	if err != nil {
		return workErr(p, err)
	}
	armFollowUp(root, me, result, nil, "review_request", followUp, stdout)
	if o.flag("json") {
		return 0, printJSON(stdout, result)
	}
	return 0, printSent(p, stdout, "sent", result, "review_request")
}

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
	as := ""
	if me == config.UserHandle {
		as = " --as user"
	}
	text := "남은 일:\n"
	for i, r := range open {
		if i == remainingRows {
			text += fmt.Sprintf("  외 %d건 → orai inbox --open%s\n", len(open)-i, as)
			break
		}
		text += fmt.Sprintf("  %s  %s  from %s  %s  %s%s\n", kindTitles[r.Kind], mail.ShortID(r.ID), r.With, r.Thread, r.Status, sinceText(r.Since, time.Now()))
	}
	for i, h := range notes {
		if i == remainingRows {
			text += fmt.Sprintf("  외 %d건 → orai handoff --list\n", len(notes)-i)
			break
		}
		text += fmt.Sprintf("  인계  %s  %s  %s\n      읽기: %s · 끝나면: %s\n", mail.ShortID(h.ID), workName(h.Work), h.Subject,
			handoffCommand("show", h.Work), handoffCommand("close", h.Work))
	}
	_, err = io.WriteString(out, text)
	return err
}

// jobCites turns each --job ID into a line naming the job's task, result and whether its
// worktree still holds the same code, so the reader need not look it up first.
func jobCites(p *project.Project, o options) ([]string, error) {
	var lines []string
	for _, id := range o.lists["job"] {
		v, err := job.Show(p, id)
		if err != nil {
			var usage *job.UsageError
			if errors.As(err, &usage) {
				return nil, usagef("--job %s: %s", id, usage.Error())
			}
			return nil, fmt.Errorf("--job %s: %w", id, err)
		}
		note := codeNote(v)
		if v.ChangedWhileWaiting != nil && *v.ChangedWhileWaiting {
			note += "; the code changed while it waited"
		}
		lines = append(lines, fmt.Sprintf("job: %s %s %s (%s)", v.ID, v.Task, v.Status, note))
	}
	return lines, nil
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
	hint := "orai inbox --open"
	if total >= manyOpen {
		// Many open requests usually mean old ones handled elsewhere and never closed.
		hint += "; close old ones handled elsewhere: orai inbox --close --before 14d --dry-run"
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
	_, err = fmt.Fprintln(stdout, "read one again: orai inbox <ID> --again")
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

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

const roleHelp = `usage: orai role rename <old> <new> [--dry-run]
       orai role remove <name> [--dry-run]

Carry what a renamed or removed role left behind. Orai never edits orai.toml: rename or
remove the role there first (and end its session), then:

  rename <old> <new>    move the old name's mailbox (unread messages included), saved
                        conversation and notification state, and its guide when <new>
                        has none yet, to <new>. Messages others already sent keep the old
                        name in their headers
  remove <name>         move them into .orai/archive/<name>-<time>/; nothing is deleted
  --dry-run             print what would move and change nothing

Both record what became of the old name (.orai/renamed-roles.json): a message sent or
replied to that name is then refused with the new name or the archive, not delivered.
` + "`orai doctor`" + ` (roles.leftover) lists what removed or renamed roles left.
`

func runRoleCommand(argv []string, stdout io.Writer) (int, error) {
	return withProject(argv, map[string]bool{"dry-run": false}, func(p *project.Project, o options) (int, error) {
		switch {
		case len(o.args) == 3 && o.args[0] == "rename":
			return 0, runtime.RenameRole(p, o.args[1], o.args[2], o.flag("dry-run"), stdout)
		case len(o.args) == 2 && o.args[0] == "remove":
			return 0, runtime.RemoveRole(p, o.args[1], o.flag("dry-run"), stdout)
		case len(o.args) == 0:
			fmt.Fprint(stdout, roleHelp)
			return exitUsage, nil
		}
		return exitUsage, usagef("usage: orai role rename <old> <new> | orai role remove <name> [--dry-run]")
	})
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
