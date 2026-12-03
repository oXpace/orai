package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/work"
)

const todoHelp = `usage: orai todo <role|user> <change>[:<task>] [BODY | --body TEXT | --file PATH]
       orai todo <role|user> --name <short name> (BODY | --body TEXT | --file PATH)
       orai todo accept|reject|block|done <ID> [BODY | --body TEXT | --file PATH]
       orai todo list [--json]
       orai todo --batch <file|-> [--json]

Hand work over and answer it; Orai writes the format (kind todo, the thread, the first
line, the state line), you write only the content.

  <role> <change>[:<task>]   hand over a change of this worktree (openspec/changes/<change>),
                        or one task of it by its tasks.md number (add-x:1.2). The body,
                        optional, says which scenarios to satisfy
  <role> --name N       hand over work without a change; the body gives the completion
                        conditions (thread todo/N)
  accept <ID>           take a received todo (body optional)
  reject <ID>           refuse it; the body says why
  block <ID>            say you are stuck; the body says what you need
  done <ID>             report it finished; the body is the report
  list [--all]          open todos in your own mailbox, received and sent, with their
                        latest state (대기 until answered); --all adds done and refused
                        ones. Only todos in the format above are tracked (not older or
                        free-form ones). Reads only your mailbox

  --batch FILE|-         hand over several todos at once from a JSON array, such as
                        [{"to":"engineer","change":"add-x","task":"1.1"},
                         {"to":"reviewer","name":"check-a","body":"..."}]
                        (keys: to; change and task, or name; body or file). Every item
                        is checked first and nothing is sent if one is wrong (exit 2).
                        A todo you already sent (same recipient, thread and first line)
                        is skipped with its earlier ID, so running a list again sends
                        only what failed. One line per item: sent|skipped|failed

Outside a role session add --as user. The answers are status messages whose second line
is 상태: 수락|반려|막힘|완료. ` + "`orai send --kind todo`" + ` still works, and is the way to
reach a role named like an action here (list, accept, reject, block, done).
`

const reviewHelp = `usage: orai review <role|user> <change> [BODY | --body TEXT | --file PATH] [--again <ID>]
       orai review approve|changes <ID> [BODY | --body TEXT | --file PATH]

Ask for a review of committed work and give the verdict; Orai writes the format.

  <role> <change>       ask for a review of this worktree's HEAD (named in the first
                        line, change: <change> commit: <SHA>). Refused while the worktree
                        has uncommitted changes
  --again <ID>          a new round: names the verdict you received and addressed
  approve <ID>          approve a received review request (body optional)
  changes <ID>          ask for changes; the body says what must change

Outside a role session add --as user. Verdicts are review_response messages whose second
line is 판정: 승인|수정 요청. A role named approve or changes is reached with
` + "`orai send --kind review_request`" + `.
`

var todoAnswers = map[string]bool{"accept": true, "reject": true, "block": true, "done": true}
var reviewVerdicts = map[string]bool{"approve": true, "changes": true}

// workBody reads the body given after the leading arguments: a positional argument,
// --body or --file, or piped stdin when the answer needs a body. Whether an empty body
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
	o, err := parse(argv, map[string]bool{"project": true, "as": true, "json": false, "body": true, "file": true, "name": true, "job": true, "all": false, "batch": true})
	if err != nil {
		return exitUsage, err
	}
	if o.has("batch") {
		if len(o.args) > 0 || o.has("body") || o.has("file") || o.has("name") || o.has("job") || o.flag("all") {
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
		if len(o.args) != 1 || o.has("name") || o.has("body") || o.has("file") || o.has("job") {
			return exitUsage, usagef("usage: orai todo list [--json]")
		}
		items, err := work.List(root, me, o.flag("all"))
		if err != nil {
			return 1, err
		}
		if o.flag("json") {
			return 0, printJSON(stdout, items)
		}
		if len(items) == 0 {
			fmt.Fprintln(stdout, "no open todos in your mailbox (--all includes done and refused ones)")
			return 0, nil
		}
		for _, it := range items {
			arrow := "from " + it.With
			if it.Direction == "sent" {
				arrow = "to " + it.With
			}
			fmt.Fprintf(stdout, "%s  %-8s %-4s %s  %s\n", it.ID, it.Direction, it.State, arrow, it.Line)
		}
		return 0, nil
	case todoAnswers[action]:
		if len(o.args) < 2 || o.has("name") {
			return exitUsage, usagef("usage: orai todo %s <ID> [BODY | --body TEXT | --file PATH]", action)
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
		return 0, printSent(stdout, "replied", result, "")
	}
	// Handing over: <role> <change>[:<task>] or <role> --name N.
	if o.has("job") {
		return exitUsage, usagef("--job goes with `orai todo done`")
	}
	if err := knownHandle(p, action); err != nil {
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
	result, err := work.Assign(root, me, action, ref, body)
	if err != nil {
		return workErr(p, err)
	}
	if o.flag("json") {
		return 0, printJSON(stdout, result)
	}
	return 0, printSent(stdout, "sent", result, "todo")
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
	}
	plans := make([]planned, len(items))
	var problems []string
	worktree := ""
	for i, item := range items {
		fail := func(err error) { problems = append(problems, fmt.Sprintf("item %d: %v", i+1, err)) }
		if err := knownHandle(p, item.To); err != nil {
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
		plans[i] = planned{ref, body}
	}
	if len(problems) > 0 {
		return exitUsage, usagef("nothing was sent:\n  %s", strings.Join(problems, "\n  "))
	}
	root := mail.Root(p.MailRoot())
	already, err := work.SentTodos(root, me)
	if err != nil {
		return 1, err
	}
	results := make([]work.BatchResult, len(items))
	status := 0
	for i, item := range items {
		ref := plans[i].ref
		r := work.BatchResult{Item: i + 1, To: item.To, Thread: ref.Thread()}
		if id, sent := already[work.TodoKey(item.To, ref.Thread(), ref.FirstLine())]; sent {
			r.Result, r.ID = "skipped", id
		} else if sent, err := work.Assign(root, me, item.To, ref, plans[i].body); err != nil {
			r.Result, r.Reason, status = "failed", retiredErr(p, err).Error(), 1
		} else {
			r.Result, r.ID = "sent", sent.ID
			already[work.TodoKey(item.To, ref.Thread(), ref.FirstLine())] = sent.ID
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
	o, err := parse(argv, map[string]bool{"project": true, "as": true, "json": false, "body": true, "file": true, "again": true, "job": true})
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
		if len(o.args) < 2 || o.has("again") {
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
		return 0, printSent(stdout, "replied", result, "")
	}
	if err := knownHandle(p, action); err != nil {
		return exitUsage, err
	}
	if len(o.args) < 2 {
		return exitUsage, usagef("usage: orai review <role|user> <change> [BODY] [--again <ID>]")
	}
	ref, err := work.ParseRef(o.args[1])
	if err != nil || ref.Task != "" {
		return exitUsage, usagef("usage: orai review <role|user> <change> (a change name, without a task)")
	}
	worktree, err := callerWorktree(p)
	if err != nil {
		return exitUsage, err
	}
	body, err := workBody(o, 2, stdin, false)
	if err != nil {
		return workErr(p, err)
	}
	cites, err := jobCites(p, o)
	if err != nil {
		return workErr(p, err)
	}
	result, err := work.RequestReview(root, me, action, worktree, ref.Change, o.get("again"), body, cites...)
	if err != nil {
		return workErr(p, err)
	}
	if o.flag("json") {
		return 0, printJSON(stdout, result)
	}
	return 0, printSent(stdout, "sent", result, "review_request")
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
		lines = append(lines, fmt.Sprintf("job: %s %s %s (%s)", v.ID, v.Task, v.Status, codeNote(v)))
	}
	return lines, nil
}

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
	_, err = fmt.Fprintf(out, "unanswered: %s (orai inbox --open)\n", strings.Join(parts, ", "))
	return err
}

// closedPath is where this computer keeps the requests me marked handled.
func closedPath(p *project.Project, me string) string {
	return filepath.Join(p.StateDir(), "open-requests", me+".json")
}

// runOpen prints the open requests (--open, with --sent the ones me sent), or marks one
// received request handled (--close).
func runOpen(p *project.Project, root mail.Root, me string, o options, stdout io.Writer) (int, error) {
	if id := o.get("close"); id != "" {
		full, err := receivedRequest(root, me, id)
		if err != nil {
			return 1, err
		}
		if err := work.MarkClosed(closedPath(p, me), full, time.Now()); err != nil {
			return 1, err
		}
		_, err = fmt.Fprintf(stdout, "closed %s on this computer (no message was sent)\n", mail.ShortID(full))
		return 0, err
	}
	closed, err := work.LoadClosed(closedPath(p, me))
	if err != nil {
		return 1, err
	}
	open, err := work.Open(root, me, o.flag("sent"), closed)
	if err != nil {
		return 1, err
	}
	if o.flag("json") {
		return 0, printJSON(stdout, open)
	}
	if len(open) == 0 {
		what := "received request is open"
		if o.flag("sent") {
			what = "request you sent is open"
		}
		_, err := fmt.Fprintf(stdout, "no %s\n", what)
		return 0, err
	}
	for _, r := range open {
		who := "from " + r.With
		if r.Direction == "sent" {
			who = "to " + r.With
		}
		line := fmt.Sprintf("%s  %s  %s  %s  %s", mail.ShortID(r.ID), who, r.Kind, r.Thread, r.Created)
		if r.Subject != "" {
			line += "  " + r.Subject
		}
		if _, err := fmt.Fprintf(stdout, "%s  [%s]\n", line, r.Status); err != nil {
			return 1, err
		}
	}
	_, err = fmt.Fprintln(stdout, "read one again: orai inbox <ID> --again")
	return 0, err
}

// receivedRequest resolves id (short or full) to a request me received.
func receivedRequest(root mail.Root, me, id string) (string, error) {
	msg, err := root.Original(me, id)
	if err != nil {
		return "", fmt.Errorf("no message %s in your inbox: %w", id, err)
	}
	h := msg.Header
	if h.From == me || !contains(work.RequestKinds, h.Kind) {
		return "", usagef("message %s is not a request you received (question, todo, review_request)", id)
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
