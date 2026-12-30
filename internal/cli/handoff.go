package cli

import (
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/work"
)

const handoffHelp = `usage: orai handoff [--work NAME] [BODY | --body TEXT | --file PATH]
       orai handoff --show [--work NAME] [--json]
       orai handoff --list [--json]
       orai handoff --close [--work NAME] [REASON]

A short note from a role to its next session: what the goal is, what is done, what is
left, the decisions and blockers, and the next step, with the IDs of the records (PR,
issue, message, job) instead of copies of them. The conversation itself stays with the
provider; this is what the next session would otherwise have to dig out again.

  (write)          file the note in your own mailbox (kind status, label handoff,
                   thread handoff/<role>[/<NAME>]). It replaces the previous note of
                   the same work (refs) and wakes nobody. At most 16 KiB. BODY -
                   reads it from stdin
  --work NAME      one of several works of the role (lowercase, digits, dashes)
  --show           the latest open note's body (all of them listed when there are
                   several works and no --work)
  --list           the latest note of each work, ended ones included
  --close          end the work's handoff (label handoff-closed): it is no longer
                   offered to new sessions

A new session of the role, and a session after /clear, is told about the open notes
(up to three: work, ID, age, subject) and reads them with --show. A resumed or
compacted session is not told again. A note approves, closes or receives nothing.
`

func runHandoff(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "json": false, "work": true, "show": false, "list": false,
		"close": false, "body": true, "file": true})
	if err != nil {
		return exitUsage, err
	}
	if o.flag("help") {
		fmt.Fprint(stdout, handoffHelp)
		return 0, nil
	}
	modes := 0
	for _, m := range []string{"show", "list", "close"} {
		if o.flag(m) {
			modes++
		}
	}
	if modes > 1 {
		return exitUsage, usagef("use one of --show, --list, --close")
	}
	work_ := o.get("work")
	if err := work.CheckWork(work_); err != nil {
		return exitUsage, err
	}
	p, me, code, err := mailIdentity(o, false)
	if err != nil {
		return code, err
	}
	if me == "" || me == config.UserHandle {
		return 1, errors.New("orai handoff is for a role session: it leaves a note to the role's next session")
	}
	root := mail.Root(p.MailRoot())
	switch {
	case o.flag("list"), o.flag("show"):
		if o.flag("list") && (o.has("work") || len(o.args) > 0) {
			return exitUsage, usagef("usage: orai handoff --list [--json]")
		}
		if len(o.args) > 0 || o.has("body") || o.has("file") {
			return exitUsage, usagef("usage: orai handoff --show [--work NAME] [--json]")
		}
		all, err := work.Handoffs(root, me)
		if err != nil {
			return 1, err
		}
		if o.flag("list") {
			for i := range all {
				all[i].Body = ""
			}
			if o.flag("json") {
				return 0, printJSON(stdout, all)
			}
			if len(all) == 0 {
				_, err := fmt.Fprintln(stdout, p.Next.Guidance("no handoff yet; `orai handoff <note>` leaves one"))
				return 0, err
			}
			for _, h := range all {
				fmt.Fprintln(stdout, handoffLine(h))
			}
			return 0, nil
		}
		var shown []work.Handoff
		for _, h := range all {
			if h.Work == work_ && o.has("work") || !o.has("work") && !h.Closed {
				shown = append(shown, h)
			}
		}
		if o.has("work") && len(shown) == 1 && shown[0].Closed {
			if o.flag("json") {
				return 0, printJSON(stdout, shown[0])
			}
			_, err := fmt.Fprintf(stdout, "the handoff of %s was ended (%s): %s\n", workName(work_), mail.ShortID(shown[0].ID), shown[0].Subject)
			return 0, err
		}
		if len(shown) == 0 {
			if o.flag("json") {
				return 0, printJSON(stdout, []work.Handoff{})
			}
			_, err := fmt.Fprintf(stdout, "no open handoff%s\n", map[bool]string{true: " for --work " + work_, false: ""}[o.has("work")])
			return 0, err
		}
		if len(shown) > 1 {
			for i := range shown {
				shown[i].Body = ""
			}
			if o.flag("json") {
				return 0, printJSON(stdout, shown)
			}
			for _, h := range shown {
				fmt.Fprintln(stdout, handoffLine(h))
			}
			_, err := fmt.Fprintln(stdout, "read one: "+p.Next.Command("orai handoff --show --work <NAME>"))
			return 0, err
		}
		if o.flag("json") {
			return 0, printJSON(stdout, shown[0])
		}
		h := shown[0]
		_, err = fmt.Fprintf(stdout, "== handoff %s · %s · %s ==\n%s", mail.ShortID(h.ID), workName(h.Work), h.Created, h.Body)
		return 0, err
	case o.flag("close"):
		if len(o.args) > 1 || o.has("body") || o.has("file") {
			return exitUsage, usagef("usage: orai handoff --close [--work NAME] [REASON]")
		}
		reason := ""
		if len(o.args) == 1 {
			reason = o.args[0]
		}
		sent, err := work.CloseHandoff(root, me, work_, reason)
		return handoffResult(sent, err, o, stdout, "ended the handoff of "+workName(work_))
	}
	if len(o.args) > 1 {
		return exitUsage, usagef("usage: orai handoff [--work NAME] [BODY | --body TEXT | --file PATH]")
	}
	withBody := o
	withBody.args = append([]string{"handoff"}, o.args...)
	body, err := readBody(withBody, stdin)
	if err != nil {
		return 1, err
	}
	sent, err := work.WriteHandoff(root, me, work_, body)
	return handoffResult(sent, err, o, stdout, "left a handoff for the next session of "+me+" ("+workName(work_)+")")
}

func handoffResult(sent mail.SendResult, err error, o options, stdout io.Writer, done string) (int, error) {
	var usage *work.UsageError
	if errors.As(err, &usage) {
		return exitUsage, usagef("%s", usage.Error())
	}
	if err != nil {
		return 1, err
	}
	if o.flag("json") {
		return 0, printJSON(stdout, sent)
	}
	_, err = fmt.Fprintf(stdout, "%s: %s (no one is notified)\n", done, mail.ShortID(sent.ID))
	return 0, err
}

func handoffLine(h work.Handoff) string {
	state := "open"
	if h.Closed {
		state = "ended"
	}
	age := ""
	if at, err := time.Parse(time.RFC3339Nano, h.Created); err == nil {
		age = " · " + work.FormatAge(time.Since(at)) + " 전"
	}
	return fmt.Sprintf("%s  %-5s  %s%s  %s", mail.ShortID(h.ID), state, workName(h.Work), age, h.Subject)
}

func workName(w string) string {
	if w == "" {
		return "(기본)"
	}
	return w
}

// handoffCommand is `orai handoff --<mode>` for one work.
func handoffCommand(mode, w string) string {
	if w == "" {
		return "orai handoff --" + mode
	}
	return "orai handoff --" + mode + " --work " + w
}
