package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/work"
)

// The message commands print text by default, in the shape `orai read` uses for a
// message, so an agent reads the result as it is; --json prints the full record.

func printMessage(out io.Writer, h mail.Header, body, box string) error {
	state := ""
	if box != "" {
		state = " (" + box + ")"
	}
	fmt.Fprintf(out, "== message %s%s ==\nfrom: %s\nto: %s\nthread: %s\ncreated: %s\n", h.ID, state, h.From,
		strings.Join(h.To, ", "), h.Thread, h.Created)
	if h.Kind != "" {
		fmt.Fprintf(out, "kind: %s\n", h.Kind)
	}
	if h.Subject != "" {
		fmt.Fprintf(out, "subject: %s\n", h.Subject)
	}
	if len(h.Refs) > 0 {
		fmt.Fprintf(out, "refs: %s\n", strings.Join(h.Refs, ", "))
	}
	fmt.Fprintf(out, "\n%s", body)
	if !strings.HasSuffix(body, "\n") {
		fmt.Fprintln(out)
	}
	return nil
}

func printAlreadyReceived(out io.Writer, next project.Next, r mail.ReadResult) error {
	h := r.Header
	when := ""
	if r.ReceivedAt != "" {
		when = " at " + r.ReceivedAt
	}
	fmt.Fprintf(out, "== message %s: already received%s ==\nfrom: %s\nto: %s\nthread: %s\ncreated: %s\n", h.ID, when, h.From,
		strings.Join(h.To, ", "), h.Thread, h.Created)
	if h.Kind != "" {
		fmt.Fprintf(out, "kind: %s\n", h.Kind)
	}
	fmt.Fprintln(out)
	fmt.Fprintf(out, "Not shown again and must not be processed a second time. To read it on purpose: %s\n", next.Command("orai inbox "+h.ID+" --again"))
	return nil
}

func printPeek(out io.Writer, next project.Next, items []mail.ListItem) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(out, "no new messages")
		return err
	}
	for _, it := range items {
		fmt.Fprintf(out, "%s  from %s  %s  %s  %s  %s\n", it.ID, it.From, orDash(it.Kind), orDash(it.Thread), it.Created, orDash(it.Subject))
	}
	fmt.Fprintf(out, "%d new message(s), headers only and not received. Open them one at a time with `%s` and read each to the end\n", len(items), next.Command("orai inbox <ID>"))
	return nil
}

func printDrained(out io.Writer, next project.Next, r mail.DrainResult, limit int) error {
	for i, it := range r.Drained {
		if i > 0 {
			fmt.Fprintln(out)
		}
		body := ""
		if it.Body != nil {
			body = *it.Body
		}
		h := mail.Header{ID: it.ID, From: it.From, To: it.To, Thread: it.Thread, Subject: it.Subject,
			Created: it.Created, Kind: it.Kind}
		printMessage(out, h, body, "")
		printCloseWith(out, next, h, body)
		if it.ReceiptError != "" {
			fmt.Fprintf(out, "note: received, but its receipt was not written yet (%s); the next `%s` writes it\n", it.ReceiptError, next.Command("orai inbox "+it.ID))
		}
	}
	for _, d := range r.DeadLettered {
		where := d.Path
		if d.Error != "" {
			where = "not moved: " + d.Error
		}
		fmt.Fprintf(out, "note: unreadable message %s set aside (%s): %s\n", d.ID, d.Reason, where)
	}
	if len(r.Drained) > 0 {
		fmt.Fprintln(out)
	}
	switch {
	case r.Count == 0:
		fmt.Fprintln(out, "no new messages")
	case limit > 0 && r.Count >= limit:
		fmt.Fprintf(out, "received %d message(s); more may be waiting: run `%s` again\n", r.Count, next.Command("orai inbox --all"))
	default:
		fmt.Fprintf(out, "received %d message(s)\n", r.Count)
	}
	return nil
}

// printSent says what was sent, and warns of a recipient that runs but gets no
// notification: the message waits in its mailbox.
func printSent(p *project.Project, out io.Writer, verb string, r mail.SendResult, kind string) error {
	if kind == "" {
		kind = r.Kind
	}
	line := fmt.Sprintf("%s %s to %s (thread %s", verb, r.ID, strings.Join(r.To, ", "), r.Thread)
	if kind != "" {
		line += ", kind " + kind
	}
	if r.InReplyTo != "" {
		line += ", re " + r.InReplyTo
	}
	fmt.Fprintln(out, line+")")
	if !r.Outbox.Written {
		fmt.Fprintf(out, "note: delivered, but the sender's copy was not written: %s\n", r.Outbox.Error)
	}
	printNotReady(p, out, r.To)
	return nil
}

func printNotReady(p *project.Project, out io.Writer, to []string) {
	for _, name := range to {
		role, ok := p.Config.Roles[name]
		if !ok {
			continue
		}
		if n := runtime.SessionState(p, role).NotReady; n != nil && n.Lasting(time.Now()) {
			fmt.Fprintf(out, "note: %s is running but gets no notification (%s); the message waits in its mailbox. Check: %s\n", name, n.Text(), p.Next.Command("orai doctor"))
		}
	}
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// printCloseWith names the command that closes a received request (#113 Q2): the next
// message is part of the work, so the reader need not look it up.
func printCloseWith(out io.Writer, next project.Next, h mail.Header, body string) {
	if len(h.To) == 1 && h.To[0] == h.From {
		return // a note to oneself owes nobody an answer
	}
	if close := work.CloseWith(h, body); close != "" {
		fmt.Fprintf(out, "닫기: %s\n", next.Command(close))
	}
}
