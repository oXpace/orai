package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/job"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/work"
)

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

// callerFolder is p's folder in the worktree the caller is in, or p's own folder when the
// caller is elsewhere or that worktree does not have the project.
func callerFolder(p *project.Project) string {
	top, err := callerWorktree(p)
	if err != nil {
		return p.Root
	}
	rel, err := filepath.Rel(project.WorktreeRoot(p.Root), p.Root)
	if err != nil {
		return p.Root
	}
	dir := filepath.Join(top, rel)
	if _, err := os.Stat(filepath.Join(dir, project.ConfigName)); err != nil {
		return p.Root
	}
	return dir
}

// withDocs is what a review request or a finished todo prints as JSON.
type withDocs struct {
	mail.SendResult
	// DocsToCheck are the documents that describe what this work changed and that it
	// neither updated nor recorded as checked.
	DocsToCheck []string `json:"docs_to_check,omitempty"`
}

// printDocs names the documents to check in one line, when there are any.
func printDocs(p *project.Project, out io.Writer, docs []string) error {
	if len(docs) == 0 {
		return nil
	}
	more := ""
	if len(docs) > remainingRows {
		docs, more = docs[:remainingRows], fmt.Sprintf(" 외 %d건", len(docs)-remainingRows)
	}
	_, err := fmt.Fprintf(out, "문서 확인: %s%s. 이 작업이 바꾼 경로를 설명한다. 고치거나 Docs-Checked로 기록한다 → %s\n", strings.Join(docs, ", "), more, p.Next.Command("orai doctor"))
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

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
