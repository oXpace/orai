package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/work"
)

// alreadyReceivedNotice is what `orai msg inbox <ID>` says for a message received before.
const alreadyReceivedNotice = "This message was already received, so it is not shown again and must not be processed a second time. To read it again on purpose: "

var msgHelp = `usage: orai inbox [ID...] [--again] [--json] [--as user]
       orai inbox --all [--limit N] [--json]
       orai inbox --open [--sent] [--kind K] [--thread T] [--before W] [--since W] [--stale D] [--limit N] [--why] [--json]
       orai inbox --close [--sent] (<ID>... | --before W [--since W] [--kind K] [--thread T] [--dry-run [--why]])
       orai inbox --settle --before W [--to <role>] [--thread T] [--dry-run] [--json]
       orai inbox --settle <old-ID> --superseded-by <new-ID> --reason TEXT [--dry-run] [--json]
       orai send <role|user>[,<role>...] [BODY | --body TEXT | --file PATH] [--kind K] [--thread T] [--json] [--as user]
       orai reply <ID> [BODY | --body TEXT | --file PATH] [--kind K | --deviation] [--json] [--as user]
       orai reply --thread <thread> [BODY | ...]   (the latest message received on that thread)

Messages between roles. ` + "`orai msg inbox|send|reply`" + ` is the same command.
Inside a role session the sender is that role. Outside one (your own terminal), add
--as user. The body is the argument after the recipient or ID (- reads it from
stdin), --body, --file, or piped stdin; it is sent as written, never run.

  inbox                 list pending messages, headers only (ID, from, kind, thread,
                        subject), without receiving them: they stay pending until opened
                        by ID. --headers and --peek are the same
  inbox ID              receive one message with its whole body; read it to the end
                        before acting on it. If it was already received (for
                        example by an earlier ` + "`orai inbox --all`" + `), only its header and
                        "already received" are printed, so a late notification
                        does not cause the same work twice; --again shows the body
  inbox ID ID ...       the same for each ID (one notification's): a missing ID is
                        reported and the rest are still received (exit code 1)
  inbox --all           receive every pending message at once (marks them read), each
                        with its whole body, at most --limit (20); for scripts
  inbox --open          the requests you received (question, todo, review_request, and
                        a decision asked for) that are still open, even when no new
                        message is left: one line each, no body, nothing received. A
                        decision is asked for by a first message (one that answers
                        nothing) of kind decision on a thread decision/...
                        A request closes only with the answer it asks for: an answer to
                        a question or a decision (orai reply); a todo's latest 상태 line
                        완료 or 반려 (orai todo done|reject, whatever the todo's format);
                        a review verdict. 수락 and 막힘 are shown, and close nothing.
                        So is any other reply (progress, a question back, a deviation):
                        답함, 최종 답|결정|판정 대기; a todo then shows 답 있음, 상태 미확인.
                        답 없음 means nothing was answered
  inbox --open --sent   the requests you sent that wait for an answer. A todo or review
                        request sent to several closes when each recipient has closed it;
                        until then the status gives each recipient's state (--json:
                        recipients[] with name, status, closed, answered_at). A recipient
                        a partial send missed shows as 배달 안 됨 and is not waited for.
                        An answer labelled done, merged, closed or wontfix (AMQ) closes too
                        Each line ends with how long the request has waited since its
                        latest answer (or since it was sent; --json: since), longest first
  --why                  with --open (or --close --dry-run): under each request, the
                        messages whose refs name it (근거: ID, from, kind, time, label,
                        상태 line, a replacement and its reason) and, marked 참고, the
                        rest of its thread after it, which are not its answer. Headers
                        only; nothing is received or closed (--json: evidence, related)
  --kind, --thread, --before, --since, --stale, --limit
                        narrow --open (W is a date such as 2026-12-01 or an age such as
                        14d; --stale D keeps requests waiting at least D, such as 3d, 12h
                        or 30m; --limit keeps the N waiting longest)
  inbox --close ID...   mark requests handled without answering, on this computer only
                        (.orai/open-requests/); nobody is told. With --sent, requests you
                        sent. Instead of IDs, conditions close every open request they
                        select: orai inbox --close --before 14d --dry-run shows them first
  inbox --settle        settle the open requests you sent before --before, for both sides:
                        one passive decision labelled settled-through per recipient and
                        thread (AMQ thread settle), which closes that recipient's requests
                        on that thread up to the newest one. --to and --thread narrow it;
                        --dry-run shows the groups and sends nothing. Requests labelled
                        pinned, standing-order or handoff are left out (close them by ID)
  inbox --settle <old-ID> --superseded-by <new-ID> --reason TEXT
                        replace a request you sent by a newer one you sent (AMQ thread
                        settle --superseded-by): the same passive marker, carrying the
                        successor and reason, closes the old one for both sides. Refused
                        when it would also close an earlier open request on that thread
  reply <ID>            answer a message. A decision asked for takes one decision from you:
                        a second one is refused (exit 2) with the ID of the first and
                        the command that tells the requester the decision changed
  reply <ID> --deviation REASON
                        tell the requester why you will not do it as asked: a status reply
                        labelled deviation, REASON as its subject. The request stays open
  After a reply, the requests still open for you and your open handoffs follow (3 of
  each, oldest first), as after orai todo done. Not with --json
  A due follow-up (orai todo|review --follow-up) becomes a notice in your inbox when the
  role's notifier or orai inbox next looks
  send a,b --thread T   one message to several recipients; --thread is required
  --kind K              one of: ` + strings.Join(mail.Kinds, ", ") + `
  --json                print the full record as JSON (for scripts); text otherwise

A long body: pipe it in with a quoted heredoc, so the shell changes nothing in it:
  orai reply <ID> <<'EOF'
  ...Markdown...
  EOF
A message to yourself (a note to keep, such as ` + "`orai todo <your role> --name ...`" + `) is
filed as already received: no notification, nothing pending.

Output is text: each message as ` + "`orai read`" + ` shows one, and one line per send or reply.
`

// inboxOne receives one message by ID: the record `--json` prints and a function that
// prints it as text. A message received before is reported as such (a late
// notification), without its body unless again.
func inboxOne(next project.Next, root mail.Root, me, id string, again bool) (any, func(io.Writer) error, error) {
	result, err := root.Read(me, id)
	if err != nil {
		return nil, nil, err
	}
	if result.AlreadyReceived && !again {
		// A late notification for a message that was already drained: say so
		// instead of handing the body over as if it were new work.
		return struct {
			AlreadyReceived bool        `json:"already_received"`
			ReceivedAt      string      `json:"received_at,omitempty"`
			Notice          string      `json:"notice"`
			Header          mail.Header `json:"header"`
		}{true, result.ReceivedAt, alreadyReceivedNotice + next.Command("orai msg inbox <ID> --again"), result.Header}, func(w io.Writer) error { return printAlreadyReceived(w, next, result) }, nil
	}
	return result, func(w io.Writer) error {
		if err := printMessage(w, result.Header, result.Body, ""); err != nil {
			return err
		}
		printCloseWith(w, next, result.Header, result.Body)
		return nil
	}, nil
}

// recipients reads the recipient argument of send: one name, or several joined with
// commas (blanks around them ignored, repeats dropped). Every one must be declared.
func recipients(p *project.Project, arg string) ([]string, error) {
	var targets []string
	seen := map[string]bool{}
	for _, name := range strings.Split(arg, ",") {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		if err := knownHandle(p, name); err != nil {
			return nil, err
		}
		seen[name] = true
		targets = append(targets, name)
	}
	if len(targets) == 0 {
		return nil, usagef("usage: orai send <role|user>[,<role>...] [BODY | --body TEXT | --file PATH]")
	}
	return targets, nil
}

func readBody(o options, stdin io.Reader) (string, error) {
	var body string
	positional := len(o.args) == 2 // send <to> BODY, reply <ID> BODY
	switch {
	case o.has("file") && o.has("body"), positional && (o.has("file") || o.has("body")):
		return "", usagef("give the body once: as an argument, --body, or --file")
	case positional && o.args[1] != "-": // `-` is stdin, as in `todo --batch -` (#179)
		body = o.args[1]
	case o.has("file"):
		data, err := os.ReadFile(o.get("file"))
		if err != nil {
			return "", err
		}
		body = string(data)
	case o.has("body"):
		body = o.get("body")
	case positional && isTerminal(stdin):
		return "", errors.New("- reads the body from stdin, which is a terminal here; pipe it or use --body or --file")
	case isTerminal(stdin):
		// An interactive terminal would block waiting for EOF.
		return "", errors.New("provide the message body with --body, --file, or piped stdin")
	default:
		data, err := io.ReadAll(stdin)
		if err != nil {
			return "", err
		}
		body = string(data)
	}
	if strings.TrimSpace(body) == "" {
		return "", errors.New("message body must not be empty")
	}
	return body, nil
}

// closeWithValue turns the 0.10.0 form `--close=<ID>` into `--close <ID>`: --close is
// now a switch that takes IDs as arguments or conditions.
func closeWithValue(argv []string) []string {
	out := make([]string, 0, len(argv)+1)
	for _, a := range argv {
		if id, ok := strings.CutPrefix(a, "--close="); ok {
			out = append(out, "--close", id)
			continue
		}
		out = append(out, a)
	}
	return out
}

func runMessage(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	if len(argv) == 0 || (argv[0] != "inbox" && argv[0] != "send" && argv[0] != "reply") {
		return exitUsage, usagef("usage: orai msg inbox|send|reply ...")
	}
	action := argv[0]
	spec := map[string]bool{"project": true, "as": true, "json": false}
	switch action {
	case "inbox":
		spec["peek"], spec["headers"], spec["limit"], spec["again"], spec["all"] = false, false, true, false, false
		spec["open"], spec["sent"], spec["close"], spec["dry-run"] = false, false, false, false
		spec["kind"], spec["thread"], spec["before"], spec["since"] = true, true, true, true
		spec["stale"], spec["settle"], spec["to"] = true, false, true
		spec["why"], spec["superseded-by"], spec["reason"] = false, true, true
		argv = closeWithValue(argv)
	case "send":
		spec["body"], spec["file"], spec["kind"], spec["thread"] = true, true, true, true
	case "reply":
		spec["body"], spec["file"], spec["kind"], spec["thread"] = true, true, true, true
		spec["deviation"] = false
	}
	o, err := parse(argv[1:], spec)
	if err != nil {
		return exitUsage, err
	}
	if o.has("as") && o.get("as") != config.UserHandle {
		return exitUsage, usagef("--as only accepts %q", config.UserHandle)
	}
	if kind := o.get("kind"); !mail.ValidKind(kind) {
		return exitUsage, usagef("--kind must be one of: %s", strings.Join(mail.Kinds, ", "))
	}
	limit, hasLimit, err := o.intValue("limit")
	if err != nil {
		return exitUsage, err
	}
	if hasLimit && limit < 0 {
		return exitUsage, usagef("--limit must be non-negative")
	}
	p, me, code, err := mailIdentity(o, true)
	if err != nil {
		return code, err
	}
	root := mail.Root(p.MailRoot())
	switch action {
	case "inbox":
		if o.flag("all") && (len(o.args) > 0 || o.flag("settle") || o.flag("open") || o.flag("close") || o.flag("headers") || o.flag("peek") || o.flag("again")) {
			return exitUsage, usagef("--all takes only --limit and --json")
		}
		if o.flag("settle") {
			return runSettle(p, root, me, o, stdout)
		}
		if o.has("to") {
			return exitUsage, usagef("--to goes with --settle")
		}
		if o.has("superseded-by") || o.has("reason") {
			return exitUsage, usagef("--superseded-by and --reason go with --settle")
		}
		if o.flag("why") && !o.flag("open") && !(o.flag("close") && o.flag("dry-run")) {
			return exitUsage, usagef("--why goes with --open, or with --close --dry-run")
		}
		if o.has("stale") && !o.flag("open") {
			return exitUsage, usagef("--stale goes with --open")
		}
		if o.flag("open") || o.flag("sent") || o.flag("close") {
			if o.flag("sent") && !o.flag("open") && !o.flag("close") {
				return exitUsage, usagef("--sent goes with --open or --close")
			}
			if o.flag("close") && o.flag("open") {
				return exitUsage, usagef("--close cannot be combined with --open")
			}
			if (o.flag("open") && len(o.args) > 0) || o.flag("again") || o.flag("peek") || o.flag("headers") {
				return exitUsage, usagef("--open and --close take only --sent, --kind, --thread, --before, --since, --limit (--open), --dry-run (--close) and IDs (--close)")
			}
			if o.flag("dry-run") && !o.flag("close") {
				return exitUsage, usagef("--dry-run goes with --close")
			}
			return runOpen(p, root, me, o, stdout)
		}
		for _, name := range []string{"kind", "thread", "before", "since", "dry-run"} {
			if o.has(name) {
				return exitUsage, usagef("--%s goes with --open or --close", name)
			}
		}
		if o.flag("again") && len(o.args) == 0 {
			return exitUsage, usagef("--again needs a message ID")
		}
		if len(o.args) == 1 {
			if o.flag("peek") || o.flag("headers") || hasLimit {
				return 1, errors.New("an inbox ID cannot be combined with --headers or --limit")
			}
			record, show, err := inboxOne(p.Next, root, me, o.args[0], o.flag("again"))
			if err != nil {
				return 1, err
			}
			if !o.flag("json") {
				return 0, show(stdout)
			}
			return 0, printJSON(stdout, record)
		}
		if len(o.args) > 1 {
			// Several IDs, such as one notification's: each is received, reported as
			// already received, or not found, and one missing does not stop the rest.
			if o.flag("peek") || o.flag("headers") || hasLimit {
				return 1, errors.New("an inbox ID cannot be combined with --headers or --limit")
			}
			status := 0
			var records []any
			for i, id := range o.args {
				record, show, err := inboxOne(p.Next, root, me, id, o.flag("again"))
				if err != nil {
					status = 1
					record = map[string]string{"id": id, "error": err.Error()}
					show = func(w io.Writer) error { _, e := fmt.Fprintf(w, "== message %s: %v ==\n", id, err); return e }
				}
				records = append(records, record)
				if !o.flag("json") {
					if i > 0 {
						fmt.Fprintln(stdout)
					}
					if err := show(stdout); err != nil {
						return 1, err
					}
				}
			}
			if o.flag("json") {
				return status, printJSON(stdout, records)
			}
			return status, nil
		}
		if hasLimit && !o.flag("all") {
			return exitUsage, usagef("--limit goes with --all or --open")
		}
		// A due follow-up timer becomes a pending notice when the inbox is looked at (AMQ
		// drain); nothing is received. --open changes nothing.
		_, _ = work.PromoteFollowUps(root, me, time.Now())
		if !o.flag("all") {
			// The list: nothing is received, so a message skipped in a long output stays
			// pending until it is opened by ID (#180).
			items, err := root.ListNew(me)
			if err != nil {
				return 1, err
			}
			if !o.flag("json") {
				if err := printPeek(stdout, p.Next, items); err != nil {
					return 1, err
				}
				return 0, printUnanswered(stdout, p, root, me)
			}
			return 0, printJSON(stdout, items)
		}
		if !hasLimit {
			limit = 20
		}
		result, err := root.Drain(me, limit, true)
		if err != nil {
			return 1, err
		}
		if !o.flag("json") {
			if err := printDrained(stdout, p.Next, result, limit); err != nil {
				return 1, err
			}
			return 0, printUnanswered(stdout, p, root, me)
		}
		return 0, printJSON(stdout, result)
	case "send":
		if len(o.args) != 1 && len(o.args) != 2 {
			return exitUsage, usagef("usage: orai send <role|user> [BODY | --body TEXT | --file PATH]")
		}
		targets, err := recipients(p, o.args[0])
		if err != nil {
			return exitUsage, err
		}
		if len(targets) > 1 && o.get("thread") == "" {
			return exitUsage, usagef("--thread is required to send to %s at once", strings.Join(targets, ", "))
		}
		body, err := readBody(o, stdin)
		if err != nil {
			return 1, err
		}
		result, err := root.Send(me, targets, body, mail.SendOptions{Kind: o.get("kind"), Thread: o.get("thread")})
		return sentOutcome(p, me, result, err, o.flag("json"), stdout, "sent", o.get("kind"))
	default: // reply
		if o.has("thread") {
			// --thread picks the latest message received on it; the ID is not given.
			if len(o.args) > 1 {
				return exitUsage, usagef("usage: orai reply --thread <thread> [BODY | --body TEXT | --file PATH] (no ID)")
			}
			id, err := root.LatestInThread(me, o.get("thread"))
			if err != nil {
				return 1, err
			}
			o.args = append([]string{id}, o.args...)
		}
		if len(o.args) != 1 && len(o.args) != 2 {
			return exitUsage, usagef("usage: orai reply <ID> [BODY | --body TEXT | --file PATH]")
		}
		body, err := readBody(o, stdin)
		if err != nil {
			return 1, err
		}
		if o.flag("deviation") {
			// Why this request will not be done as asked: a status reply labelled
			// deviation, the reason as its subject; the request stays open (AMQ #2062).
			if o.has("kind") {
				return exitUsage, usagef("--deviation sends a status reply; leave out --kind")
			}
			if _, err := receivedRequest(root, me, o.args[0]); err != nil {
				return 1, err
			}
			result, err := root.ReplyWith(me, o.args[0], body, mail.SendOptions{Kind: "status",
				Labels: []string{work.DeviationLabel}, Subject: mail.FirstLine(body, 200)})
			if err != nil {
				return 1, retiredErr(p, err)
			}
			if !o.flag("json") {
				if err := printSent(p, stdout, "replied (deviation; the request stays open)", result, ""); err != nil {
					return 0, err
				}
				return 0, printRemaining(p, root, me, stdout)
			}
			return 0, printJSON(stdout, result)
		}
		result, err := work.Reply(root, me, o.args[0], body, o.get("kind"), replyLockPath(p, me))
		var answered *work.AnsweredError
		if errors.As(err, &answered) {
			return exitUsage, usagef("%v. To change the decision, send the new one: %s", err, p.Next.Command(changeDecision(answered.Request)))
		}
		if err != nil {
			return 1, retiredErr(p, err)
		}
		if !o.flag("json") {
			if err := printSent(p, stdout, "replied", result, ""); err != nil {
				return 0, err
			}
			return 0, printRemaining(p, root, me, stdout)
		}
		return 0, printJSON(stdout, result)
	}
}

// changeDecision is the command that tells the requester of an answered decision request
// that the decision changed: a status reply, since `orai send --kind decision` on that
// thread would ask the requester for a decision.
func changeDecision(id string) string {
	return "orai reply " + mail.ShortID(id) + " --kind status '결정 변경: <새 결정>'"
}

// replyLockPath orders the answers me sends from several places at once.
func replyLockPath(p *project.Project, me string) string {
	return filepath.Join(p.StateDir(), "open-requests", me+".reply.lock")
}

// hasFlag reports whether argv carries --name or --name=value.
func hasFlag(argv []string, name string) bool {
	for _, arg := range argv {
		if arg == "--" {
			return false
		}
		if arg == "--"+name || strings.HasPrefix(arg, "--"+name+"=") {
			return true
		}
	}
	return false
}
