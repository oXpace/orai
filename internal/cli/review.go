package cli

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/oXpace/orai/internal/docowners"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/work"
)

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

A review of HEAD also names (문서 확인, docs_to_check with --json) the documents [docs.owners]
maps to what this work changed and that it neither updated nor recorded as checked. This
work is what origin's default branch, and the main checkout, do not have. It is a
reminder: the request is sent either way.
BODY - reads the body from stdin (a quoted heredoc). Outside a role session add --as user.
Verdicts are review_response messages whose second
line is 판정: 승인|수정 요청. A role named approve or changes is reached with
` + "`orai send --kind review_request`" + `.
`

var reviewVerdicts = map[string]bool{"approve": true, "changes": true}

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
	var docs []string
	if of.Target == "" && of.Commit == "" { // what is reviewed is this worktree's HEAD
		docs = docowners.InThisWork(p, callerFolder(p))
	}
	if o.flag("json") {
		return 0, printJSON(stdout, withDocs{result, docs})
	}
	if err := printSent(p, stdout, "sent", result, "review_request"); err != nil {
		return 0, err
	}
	return 0, printDocs(p, stdout, docs)
}
