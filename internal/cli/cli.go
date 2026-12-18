// Package cli parses arguments, prints results and maps errors to exit codes:
// 0 success; 1 runtime failure (doctor: degraded); 2 usage/config error;
// 3 doctor: a core component is blocked.
package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/channel"
	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/docowners"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/migrate"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/setup"
	"github.com/oXpace/orai/internal/shelf"
	"github.com/oXpace/orai/internal/tools"
	"github.com/oXpace/orai/internal/uninstall"
	"github.com/oXpace/orai/internal/upgrade"
	"github.com/oXpace/orai/internal/version"
	"github.com/oXpace/orai/internal/work"
)

const exitUsage = 2

var shelfActions = map[string]bool{"init": true, "recover": true, "sync": true, "refresh": true, "check": true, "stop": true}

const setupHelp = `usage: orai setup [--role NAME=PROVIDER[:WORKTREE] ... [--local]] [--preset NAME[:SLOT=ROLE,...]]
                  [--branch NAME] [--dry-run] [--no-tools] [--interactive | --no-interactive]
                  [--project PATH]
       orai setup --backups | --restore STAMP [--dry-run]
       orai setup --apply ID[,ID...] [--user-scope] [--dry-run]
       orai setup --uninstall [--purge] [--dry-run]

Set up the project in this folder: Git repository, orai.toml, agent instructions,
mailboxes, OpenSpec, project shelf and code graph, then a diagnosis. Safe to re-run: existing
files are kept, and only what is missing is added.

in a terminal:
  Run by a person at a terminal (not in CI, not inside a role session, not --dry-run),
  setup first asks, one numbered question at a time: add Orai to mise.toml, add roles
  (when none are declared), change the document search engine (this computer only, or
  the whole project), add [integrations.openspec] or [integrations.codegraph], remove
  other tools' guidance that repeats Orai's (AMQ skills, CodeGraph's block
  and prompt hook; items in your own folders affect every project), and apply what an
  older Orai left behind. Every default is the recommended change (add Orai and the
  integration tables, remove project items, apply leftovers); items in your own folders
  default to keep. It then shows the whole plan once and changes nothing until you pick
  Proceed; Cancel or Ctrl-D changes nothing (exit 1).
  Without a terminal (an agent, CI, a role session) setup takes every default without
  asking, so both give the same result.
  --interactive         ask even when setup cannot tell a person is there (stdin must be
                        a terminal; otherwise exit 2 before reading anything)
  --no-interactive      never ask

non-interactive clean-up:
  --apply ID,...        apply exactly these of what ` + "`orai doctor`" + ` reports, without asking
                        (for a role session, an agent or CI): an older Orai's leftover by
                        its ID (setup.migrations), or another tool's guidance as
                        overlap:<path> (guidance.overlap). Only that; the rest of setup
                        does not run. Originals go to a backup run as below. One that
                        needs an answer (a choice) is refused: run setup in a terminal
  --user-scope          also allow items in your own folders (~/.agents, ~/.claude),
                        which affect every project; without it they are refused
  --dry-run             with --apply: show what would be applied, change nothing

uninstall:
  --uninstall           take out what setup put in: the Orai skill and its Claude link,
                        the Orai blocks of AGENTS.md, .gitignore, .git/info/exclude,
                        openspec/config.yaml and .codex/config.toml, a CLAUDE.md that only
                        imports AGENTS.md, and each role worktree's .miserc.local.toml.
                        Everything goes into one backup run (--restore brings it back).
                        orai.toml, role guides, role worktrees and the tools in the global
                        mise config stay (other projects use them)
  --purge               with --uninstall: also the mailboxes and Orai's local state
                        (saved conversations, logs, the QMD index), into the same run

backups:
  Every run that changes something keeps what it replaced in .orai/backups/<stamp>/
  with a manifest.json of each change (made, rewritten, edited, moved, command run).
  --backups             list the runs, newest first (runs from before 0.10 have no record
                        and cannot be restored)
  --restore STAMP       undo that run in reverse: rewritten files back, moved items back,
                        made files removed. What is there now is kept first as a new run,
                        so a restore can be undone too. An item changed since setup left
                        it is skipped (exit 1); commands such as a server stop are not
                        undone. With --dry-run it only shows the plan.

roles:
  --role NAME=PROVIDER[:WORKTREE]
                        Declare a role; repeat for more. PROVIDER is codex or claude.
                        The project's first role works in the project folder; later
                        ones default to their own worktree, .worktrees/NAME, which
                        setup adds as a git worktree on branch orai/NAME (after the
                        first commit). Give :WORKTREE to choose (":." shares the
                        project folder). A role with its own worktree gets
                        .miserc.local.toml there selecting the mise environment NAME
                        (mise.NAME.toml, created when the project uses mise).
                        Works on an existing project too: new roles are added to
                        orai.toml. A role's guide is the project's to write (point
                        guide = "..." at it); Orai never writes into one, and tells
                        each session its role, the other roles and the leader.
  --local               Declare the roles of this run in orai.local.toml instead, so
                        they exist on this computer only (see below).
  --preset manager-engineer
                        Shorthand for --role manager=codex --role engineer=claude,
                        with example guides written once for that pair. Default:
                        minimal (no roles).
  --preset manager-engineer:manager=pm,engineer=staff
                        The same pair under your own role names. The guides refer
                        to each other by those names.
  --preset manager-engineer:leader=lead
                        The leader (who sets specs and takes the decisions the pair
                        cannot) is the user by default, or a role you declare. A new
                        orai.toml writes it as leader = "...". Role sessions are told
                        the leader when they open.

shared and local settings:
  orai.toml             what the project shares, committed: collections, contexts,
                        the code graph, and the roles and defaults the team agrees on.
  orai.local.toml       this computer's own settings, next to orai.toml and never
                        committed. Optional: without it orai.toml is used as it is.
  The local file is laid over the shared one key by key. A value replaces the shared
  value; a role, collection or context that is only local is added:
      [roles.manager]             # orai.local.toml
      model = "..."               # replaces the shared model of manager, nothing else
      [integrations.shelf]
      port = 18401                # this computer uses another port
  Paths are relative to the project folder in both files. The local file cannot remove
  what orai.toml declares, and cannot set schema, name or session (the mailbox and the
  index are named from them). The merged result is checked as one declaration, and an
  error names the file. ` + "`orai doctor`" + ` (project) lists what the local file sets, and
  ` + "`orai status`" + ` shows each role's settings in effect.
  setup never writes orai.local.toml except to add a role with --local, and never
  changes what orai.toml already says.

jobs: lanes, resources and the summary task are in ` + "`orai job --help`" + `.

documents that describe code (orai.toml only):
  [docs.owners]
  "internal/cli/**" = ["docs/operations.md", "README.md"]
  Each key is a git path pattern from the project folder, each value the documents
  that describe what it matches. ` + "`orai doctor`" + ` (docs.stale) names a document whose
  paths changed, in commits or uncommitted, since the document last did. It is advice
  only and clears once the document is committed again.

examples:
  orai setup --role lead=codex --role dev=claude --role reviewer=claude
  orai setup --role reviewer=claude        # add one role later
  orai setup --dry-run                     # show what would change

options:
  --branch NAME         branch for a new repository (default trunk)
  --dry-run             print the plan and change nothing
  --no-tools            files only: skip openspec init, the shelf index/server and the
                        code graph

specs:
  A new orai.toml declares [integrations.openspec]. When OpenSpec 2 or later is
  installed (the tools step installs it), setup writes a starter
  openspec/config.yaml with test-first rules (only when there is none), keeps the Orai
  lifecycle block at its end (orai-report: a role session reports finished work;
  orai-docs: before archiving, update what docs.stale names), and
  runs ` + "`openspec init --tools claude,codex --scope global`" + ` when the project or this
  computer lacks it: OpenSpec's skills go to ~/.claude/skills and ~/.agents/skills. Role
  sessions get OPENSPEC_TELEMETRY=0 unless the table says telemetry = true. Remove the
  table to opt out.

code graph:
  With [integrations.codegraph], role sessions and the codegraph server they get run
  with CODEGRAPH_TELEMETRY=0 unless the table says telemetry = true. A CodeGraph daemon
  already running keeps the setting it started with until it restarts.
`

const runHelp = `usage: orai run <role> [--fresh] [--dry-run] [--quiet] [--project PATH]
       orai <role> ...

Start a role in this terminal, resuming exactly the conversation Orai captured for it.

  --fresh               start a new conversation (the old one stays with the provider)
  --dry-run             print the command, paths and mailbox; start nothing
  -q, --quiet           no summary at start and end; warnings and errors still show

Orai prints to stderr: three lines at start, and at exit how to continue, with a
warning only if something went wrong. Color follows the terminal and NO_COLOR.
`

const statusHelp = `usage: orai status [role] [--json] [--project PATH]
       orai status --changes [--project PATH]

Prints each role's state as a table to read (one role when named). A role stopped
with Ctrl+Z in its terminal shows 일시정지: it holds the role but answers nothing and
receives no notification (run fg there). The 미결 row counts the requests the role
received and has not closed, as its orai inbox --open does (검수, 질문, 작업, and how
many are past their deadline); it receives nothing. With [integrations.openspec], the 작업 row
counts the changes in progress in the role's worktree and their tasks left, from
` + "`openspec list --json`" + ` run there, and names the three with the most left; a
role sharing a worktree already shown says so instead. --changes lists every change
with its checked/total tasks.

--json prints JSON instead (for scripts; a list, with one entry when a role is named): the settings in effect (provider, worktree, model, effort)
and which of them orai.local.toml set ("local"; "." means the whole role), whether it
is running, its saved session, whether notifications can be delivered, the last
delivery error, pending mail, the received requests not closed as orai inbox --open
counts them ("open_requests": review_request, question, todo, late;
"open_requests_error" when they could not be counted), the OpenSpec changes in progress in its worktree
("changes": name, completed, total; "changes_error" when they could not be read),
and with QMD its part in keeping the index in step
("autosync": looking, standing by, off). "suspended": true marks a running role whose
session is stopped (Ctrl+Z).
`

const doctorHelp = `usage: orai doctor [--deep] [--json] [--project PATH]

Check this project without changing anything, and list what to do next.

  --deep                also run real shelf searches and the code graph symbol lookup
                        (loads the search models; the first run may download them),
                        and ask Claude Code whether another MCP server is named shelf
  --json                machine-readable report (every field, including details)

marks: ✓ healthy   ✗ blocked/unsupported   ! degraded/not-ready
       - not configured (optional feature off)   · not checked in this mode

exit codes: 0 healthy, 1 something needs attention, 2 usage or orai.toml error,
3 a core component (provider CLI, login, mailboxes) is blocked.

setup.migrations lists what an older Orai left behind that no other check reports
(a copied code graph PID file, a QMD index the built-in search no longer uses);
checks that already report such a leftover (project, shelf.registration,
shelf.engine) say that ` + "`orai setup`" + ` settles it.

hook.codex asks Codex (codex app-server, read-only, up to 5 seconds) whether it
trusts the Orai hook, only when a Codex role has run on this computer.
guide.<role> compares each role guide with its upstream branch as of the last
fetch; orai never fetches.
docs.stale names documents whose [docs.owners] paths changed after they did (git
history and uncommitted changes); it never changes the exit code.

What --deep verifies is set in orai.toml:
  [integrations.shelf.smoke]      lex / vec: two queries; expect: the document
                                 (path from the project folder) both must return
  [integrations.codegraph]       smoke_symbol: a symbol the index must contain
Without them, --deep only checks that searches return something.
`

// alreadyReceivedNotice is what `orai msg inbox <ID>` says for a message received before.
const alreadyReceivedNotice = "This message was already received, so it is not shown again and must not be processed a second time. To read it again on purpose: orai msg inbox <ID> --again"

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
  inbox --open          the requests you received (question, todo, review_request) that
                        are still open, even when no new message is left: one line each,
                        no body, nothing received. A request closes only with the answer
                        it asks for: an answer to a question; a todo's latest 상태 line
                        완료 or 반려 (orai todo done|reject, whatever the todo's format);
                        a review verdict. 수락 and 막힘 are shown, and close nothing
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
  reply <ID> --deviation REASON
                        tell the requester why you will not do it as asked: a status reply
                        labelled deviation, REASON as its subject. The request stays open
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

const shelfHelp = `usage: orai shelf init|recover|sync|refresh|check|stop [--project PATH]

The shelf makes this project's Markdown documents searchable with ` + "`orai search`" + `.
The standard engine is the built-in keyword search: nothing to install, start or sync,
and the commands here are not needed.

They run QMD, the optional engine for meaning search, where it is on: orai.toml says
engine = "qmd", or names no engine and this computer has an index from Orai 0.6 or
earlier. engine = "builtin" turns it off (then ` + "`orai shelf stop`" + `). With QMD, role
sessions also reach the shelf as the MCP server ` + "`shelf`" + `, the index lives in
.orai/shelf and the server listens on 127.0.0.1.

  init      first time: build the index and embeddings, start the server, verify
  recover   start the server again (after a reboot) without rebuilding, apply the
            contexts in orai.toml, verify
  sync      after editing documents: re-index what changed and verify. The server
            keeps running (it is started if it was down); searches see the change
            at once
  refresh   after changing the collections in orai.toml: drop or re-register them,
            re-index, start and verify. Needs the server stopped first
  check     verify the running server end to end; changes nothing
  stop      stop this project's server

turning QMD on:
  1. Install QMD:  mise use -g 'npm:@tobilu/qmd[node=24]'   (orai setup does it after step 2)
  2. Put engine = "qmd" under [integrations.shelf] in orai.toml.
  3. orai shelf init
     The first run downloads the embedding model (about 0.6 GB) into ~/.cache/qmd;
     the first real search downloads the search models (about 2 GB). Projects share them.
  With QMD on, ` + "`orai setup`" + ` does step 3 for you.

searching:
  orai search '<words or a question>' --in docs     (works for any agent, role or not)

after editing documents (QMD; the built-in search reads the files each time):
  While a role session runs, Orai syncs by itself a few seconds after the documents
  change (log: .orai/shelf/autosync.log). One role's process looks for the whole
  project; autosync = false under [integrations.shelf] turns it off, also for running
  sessions (orai.local.toml for this computer only). Outside sessions:
  orai shelf sync
  (no restart: sessions connected to the shelf stay connected)

settings, in orai.toml under [integrations.shelf]:
  engine = "qmd"                            turn QMD on ("builtin" turns it off)
  collections = { docs = "docs" }           name = folder (relative): every .md under it
  [integrations.shelf.collections]          or one line per collection, to split a folder:
  core = { path = "docs", pattern = "*.md" }    only the files directly in docs/
  adr  = "docs/adr"                             everything under docs/adr
                                After changing them: orai shelf stop && orai shelf refresh
  port = 18181                  fixes the server port (the default is derived from the
                                project path). Set it when the address is written in a
                                settings file, as below
  embed_model = "hf:..."        read by the first ` + "`orai shelf init`" + ` only
  [integrations.shelf.smoke]    lex, vec, expect: a query pair and the document (path
                                from the project folder) they must return, checked by
                                ` + "`orai doctor --deep`" + `
  [integrations.shelf.context]  what the documents under a folder are for, one line per
  "docs/adr" = "..."            folder (path from the project folder; "." is everything).
                                Search results carry it as ` + "`context`" + `, so a reader can tell
                                a decision record from a spec before opening either. It
                                does not change what is found. After changing it:
                                orai shelf recover (no stop, nothing is re-indexed).
                                Once the table exists the index holds exactly what it
                                declares; without it Orai leaves contexts alone

reading results:
  A result names a document as <collection>/<path inside it>; the collection's folder
  is in orai.toml. Not every client hands its model the whole result (context, snippet,
  or the text a ` + "`get`" + ` returns), so find with the shelf, then read the file itself.
  What each provider was seen to pass on: ` + doctor.DocsURL + `/compatibility.md

outside role sessions (a desktop app, a plain claude or codex):
  Role sessions are connected by Orai. Anything else reads the project's own MCP
  settings, so write the server there under the name ` + "`shelf`" + `:
    .codex/config.toml    [mcp_servers.shelf]
                          url = "http://127.0.0.1:<port>/mcp"
    Claude Code           claude mcp add --transport http --scope project shelf <url>
  ` + "`orai doctor`" + ` (shelf.registration) prints the exact address and checks that what
  those files say still matches it.

More: ` + doctor.DocsURL + `/operations.md
`

func init() {
	setup.Leftovers = migrate.Find
	runtime.MCPServers = func(p *project.Project, role config.Role) map[string]map[string]any {
		servers := shelf.MCPServers(p, role.Provider)
		for name, entry := range codegraph.MCPServers(p, role) {
			servers[name] = entry
		}
		return servers
	}
	runtime.Background = func(ctx context.Context, p *project.Project, role config.Role) {
		shelf.AutoSync(ctx, p, role.Name)
	}
	runtime.AutoSyncRole = shelf.AutoSyncRole
}

// Main runs the CLI and returns the process exit code.
func Main(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	mail.SecretWarnings = stderr
	defer func() { mail.SecretWarnings = nil }()
	code, err := dispatch(argv, stdin, stdout, stderr)
	if err == nil {
		return code
	}
	fmt.Fprintln(stderr, "orai: "+err.Error())
	var usage *UsageError
	var cfgErr *config.Error
	var runUsage *runtime.UsageError
	var migration *runtime.MigrationError
	var conflict *scaffold.Conflict
	if errors.As(err, &usage) || errors.As(err, &cfgErr) || errors.As(err, &runUsage) || errors.As(err, &migration) || errors.As(err, &conflict) ||
		project.IsNotFound(err) {
		return exitUsage
	}
	if code == 0 {
		code = 1
	}
	return code
}

// inboxOne receives one message by ID: the record `--json` prints and a function that
// prints it as text. A message received before is reported as such (a late
// notification), without its body unless again.
func inboxOne(root mail.Root, me, id string, again bool) (any, func(io.Writer) error, error) {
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
		}{true, result.ReceivedAt, alreadyReceivedNotice, result.Header}, func(w io.Writer) error { return printAlreadyReceived(w, result) }, nil
	}
	return result, func(w io.Writer) error {
		if err := printMessage(w, result.Header, result.Body, ""); err != nil {
			return err
		}
		printCloseWith(w, result.Header, result.Body)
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

func dispatch(argv []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	index, word := firstWord(argv)
	switch {
	case word == "--version" || word == "version":
		fmt.Fprintln(stdout, "orai "+version.String())
		return 0, nil
	case word == "" || word == "-h" || word == "--help" || word == "help":
		fmt.Fprint(stdout, help)
		if word == "" {
			return exitUsage, nil
		}
		return 0, nil
	case strings.HasPrefix(word, "-"):
		return exitUsage, usagef("unrecognized option %s", word)
	case !commands[word]:
		// `orai <role> ...` is short for `orai run <role> ...`.
		argv = append(append(append([]string{}, argv[:index]...), "run"), argv[index:]...)
		word = "run"
	}
	rest := append(append([]string{}, argv[:index]...), argv[index+1:]...)
	if text, ok := commandHelp[word]; ok && wantsHelp(rest) {
		fmt.Fprint(stdout, text)
		return 0, nil
	}
	switch word {
	case "setup":
		return runSetup(rest, stdin, stdout)
	case "upgrade":
		return runUpgrade(rest, stdout)
	case "run":
		return runRole(rest, stdout, stderr)
	case "status":
		return withProject(rest, map[string]bool{"json": false, "changes": false}, func(p *project.Project, o options) (int, error) {
			if o.flag("changes") && (o.flag("json") || len(o.args) > 0) {
				return exitUsage, usagef("--changes goes with plain `orai status` (the JSON always lists every change)")
			}
			switch len(o.args) {
			case 0:
				if o.flag("json") {
					return 0, runtime.Status(p, stdout)
				}
				// Text by default: each role's table, as `orai status <role>` shows it.
				names := p.Config.RoleNames()
				if len(names) == 0 {
					fmt.Fprintln(stdout, "no roles in orai.toml; `orai setup --role NAME=PROVIDER` adds one")
					return 0, nil
				}
				if err := runtime.StatusRoles(p, stdout, o.flag("changes")); err != nil {
					return 1, err
				}
				return 0, nil
			case 1:
				if o.flag("json") {
					return 0, runtime.StatusOf(p, o.args[0], stdout)
				}
				return 0, runtime.StatusRole(p, o.args[0], stdout)
			}
			return exitUsage, usagef("usage: orai status [role] [--json] | orai status --changes")
		})
	case "doctor":
		return runDoctor(rest, stdout)
	case "msg":
		return runMessage(rest, stdin, stdout)
	case "inbox", "send", "reply":
		// The same commands as `orai msg <action>`, one word shorter.
		return runMessage(append([]string{word}, rest...), stdin, stdout)
	case "search":
		return runSearch(rest, stdout)
	case "read":
		return runRead(rest, stdout)
	case "trace":
		return runTrace(rest, stdout)
	case "handoff":
		return runHandoff(rest, stdin, stdout)
	case "code":
		return runCode(rest, stdout)
	case "job":
		return runJob(rest, stdout, stderr)
	case "todo":
		return runTodo(rest, stdin, stdout)
	case "role":
		return runRoleCommand(rest, stdout)
	case "review":
		return runReview(rest, stdin, stdout)
	case "shelf":
		if o, err := parse(rest, map[string]bool{"project": true}); err == nil && len(o.args) == 0 {
			fmt.Fprint(stdout, shelfHelp)
			return exitUsage, nil
		}
		return withProject(rest, nil, func(p *project.Project, o options) (int, error) {
			if len(o.args) != 1 || !shelfActions[o.args[0]] {
				return exitUsage, usagef("usage: orai shelf init|recover|sync|refresh|check|stop (`orai shelf --help` explains each)")
			}
			return 0, shelf.Lifecycle(p, o.args[0], stdout)
		})
	case "_capture":
		// The hook command names no project: a role session carries it in ORAI_PROJECT,
		// whatever folder the session moved to. Outside one there is nothing to capture.
		if !hasFlag(rest, "project") {
			root := os.Getenv("ORAI_PROJECT")
			if root == "" {
				return 0, nil
			}
			rest = append([]string{"--project", root}, rest...)
		}
		// The turn hooks (Interrupt, StopFailure, Stop) only record; they must never fail:
		// a Stop hook that exits 2 keeps Claude from ending the turn.
		input, err := io.ReadAll(stdin)
		if err != nil {
			return 0, nil
		}
		var event struct {
			Name string `json:"hook_event_name"`
		}
		_ = json.Unmarshal(input, &event)
		code, err := withProject(rest, nil, func(p *project.Project, _ options) (int, error) {
			return 0, runtime.Capture(p, bytes.NewReader(input), stdout)
		})
		if event.Name != "" && event.Name != "SessionStart" {
			return 0, nil
		}
		return code, err
	case "_channel":
		ch, err := channel.FromEnv(version.String())
		if err != nil {
			return 1, err
		}
		return 0, ch.Run(stdin, stdout)
	}
	return exitUsage, usagef("unknown command %s", word)
}

// wantsHelp reports whether argv asks for help: `-h`/`--help` in flag position (not
// after `--`, and not as the value of the preceding flag, e.g. `--body --help`).
func wantsHelp(argv []string) bool {
	o, _ := parse(argv, map[string]bool{"project": true, "preset": true, "branch": true, "role": true, "as": true,
		"limit": true, "body": true, "file": true, "kind": true, "thread": true, "in": true, "also": true, "timeout": true, "wait-timeout": true, "name": true, "before": true, "since": true,
		"dry-run": false, "no-tools": false, "local": false, "fresh": false, "quiet": false, "q": false, "deep": false, "json": false, "peek": false, "headers": false, "again": false, "all": false})
	return o.flag("help")
}

func withProject(argv []string, spec map[string]bool, fn func(*project.Project, options) (int, error)) (int, error) {
	full := map[string]bool{"project": true}
	for k, v := range spec {
		full[k] = v
	}
	o, err := parse(argv, full)
	if err != nil {
		return exitUsage, err
	}
	target := o.get("project")
	if target == "" {
		if target, err = os.Getwd(); err != nil {
			return 1, err
		}
	}
	p, err := project.Load(target)
	if err != nil {
		return exitUsage, err
	}
	return fn(p, o)
}

func runSetup(argv []string, stdin io.Reader, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "preset": true, "branch": true, "role": true,
		"dry-run": false, "no-tools": false, "local": false, "backups": false, "restore": true,
		"interactive": false, "no-interactive": false, "apply": true, "user-scope": false, "uninstall": false, "purge": false})
	if err != nil {
		return exitUsage, err
	}
	if len(o.args) > 0 {
		return exitUsage, usagef("setup takes no positional arguments")
	}
	if o.flag("backups") || o.has("restore") {
		return runBackups(o, stdout)
	}
	if o.flag("purge") && !o.flag("uninstall") {
		return exitUsage, usagef("--purge goes with --uninstall")
	}
	if o.flag("uninstall") {
		return runUninstall(o, stdout)
	}
	if o.has("apply") {
		return runApply(o, stdout)
	}
	if o.flag("user-scope") {
		return exitUsage, usagef("--user-scope goes with --apply")
	}
	if o.flag("interactive") && o.flag("no-interactive") {
		return exitUsage, usagef("--interactive and --no-interactive contradict each other")
	}
	if o.flag("interactive") && !terminalIn(stdin) {
		return exitUsage, usagef("--interactive needs a terminal to answer in; run `orai setup` there, or drop --interactive")
	}
	// Asked only of a person at a terminal: never of a script, CI, an agent in a role
	// session, or a dry run.
	guided := !o.flag("dry-run") && !o.flag("no-interactive") && (o.flag("interactive") ||
		(terminalIn(stdin) && terminalOut(stdout) && os.Getenv("CI") == "" && os.Getenv("ORAI_ROLE") == ""))
	if o.flag("local") && len(o.lists["role"]) == 0 {
		return exitUsage, usagef("--local goes with --role: it says where the new role is declared")
	}
	preset := o.get("preset")
	if _, err := scaffold.ResolvePreset(preset); err != nil {
		return exitUsage, usagef("%v", err)
	}
	opts := scaffold.Options{Preset: preset, Branch: o.get("branch"), Local: o.flag("local")}
	for _, text := range o.lists["role"] {
		role, err := scaffold.ParseRole(text)
		if err != nil {
			return exitUsage, usagef("%v", err)
		}
		opts.Roles = append(opts.Roles, role)
	}
	var root string
	if explicit := o.get("project"); explicit != "" {
		if root, err = filepath.Abs(explicit); err != nil {
			return 1, err
		}
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			root = resolved
		}
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = project.SetupTarget(cwd)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return exitUsage, usagef("not a directory: %s", root)
	}
	// Tools first (they install what the rest runs), then OpenSpec: its init creates
	// openspec/specs, which the shelf may index.
	steps := []func(*project.Project) string{
		tools.SetupStep,
		openspec.SetupStep,
		roleenv.SetupStep,
		func(p *project.Project) string { return shelf.SetupStep(p, stdout) },
		codegraph.SetupStep,
	}
	diagnose := func(p *project.Project) []doctor.Check { return Diagnose(p, false) }
	// Without a person to ask, setup takes every default: the same result (2026-12-13).
	if !o.flag("dry-run") {
		g := &setup.Guide{In: bufio.NewReader(stdin), Out: stdout, Version: version.String(), Auto: !guided,
			LookPath: exec.LookPath, MiseUse: miseUse, UsesQMD: shelf.UsesQMD, Migrations: migrate.Find,
			StopShelf: func(p *project.Project) error { return shelf.Lifecycle(p, "stop", io.Discard) }}
		code, err := setup.RunGuided(root, opts, !o.flag("no-tools"), g, steps, diagnose)
		if errors.Is(err, setup.ErrCancelled) {
			fmt.Fprintln(stdout, err.Error())
			return 1, nil
		}
		var early setup.ErrEarlyLeftover
		if errors.As(err, &early) {
			return exitUsage, usagef("%v", err)
		}
		announceRules(root, err)
		return code, err
	}
	code, err := setup.Run(root, opts, o.flag("dry-run"), !o.flag("no-tools"), stdout, steps, diagnose)
	if !o.flag("dry-run") {
		announceRules(root, err)
	}
	return code, err
}

// announceRules tells the running roles once that the skill or guides they work by
// changed (#126). It never fails setup.
func announceRules(root string, setupErr error) {
	if setupErr != nil {
		return
	}
	if p, err := project.Load(root); err == nil {
		_ = runtime.AnnounceRules(p)
	}
}

// terminalIn and terminalOut report whether setup talks to a person: a character
// device that is not the null device (a child with no stdin reads /dev/null, which is a
// character device too). Tests replace them.
var terminalIn = func(r io.Reader) bool { f, ok := r.(*os.File); return ok && realTerminal(f) }

var terminalOut = func(w io.Writer) bool { f, ok := w.(*os.File); return ok && realTerminal(f) }

func realTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	null, err := os.Stat(os.DevNull)
	return err != nil || !os.SameFile(info, null)
}

// miseUse runs `mise use spec` in root (written as latest); mise writes its own file. Tests replace it.
var miseUse = func(root, spec string) error {
	cmd := exec.Command("mise", "use", spec)
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// runBackups lists setup's backup runs (--backups) or undoes one (--restore STAMP).
// Neither asks anything, so both work anywhere, a role session included.
func runBackups(o options, stdout io.Writer) (int, error) {
	if o.flag("backups") && o.has("restore") {
		return exitUsage, usagef("--backups lists the runs; --restore STAMP undoes one: give one of them")
	}
	for _, other := range []string{"preset", "branch", "role", "no-tools", "local", "interactive", "no-interactive"} {
		if o.has(other) {
			return exitUsage, usagef("--%s does not go with --backups or --restore", other)
		}
	}
	// The folder is found as setup finds it, not by its orai.toml: undoing the run that
	// made orai.toml leaves none, and that restore must still be listed and undone.
	var located string
	if explicit := o.get("project"); explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return 1, err
		}
		if resolved, err := filepath.EvalSymlinks(abs); err == nil {
			abs = resolved
		}
		located = abs
	} else {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		located = project.SetupTarget(cwd)
	}
	if o.flag("backups") {
		runs, err := backup.List(located)
		if err != nil {
			return 1, err
		}
		if len(runs) == 0 {
			fmt.Fprintln(stdout, "no setup backups in "+backup.Dir(located))
			return 0, nil
		}
		for _, r := range runs {
			if !r.Restorable {
				fmt.Fprintf(stdout, "%s  no record (before 0.10), not restorable: %s\n", r.Stamp, r.Folder)
				continue
			}
			paths := r.Paths
			more := ""
			if len(paths) > 3 {
				paths, more = paths[:3], fmt.Sprintf(" and %d more", len(r.Paths)-3)
			}
			line := fmt.Sprintf("%s  %d change(s): %s%s", r.Stamp, r.Entries, strings.Join(paths, ", "), more)
			if len(r.Paths) == 0 {
				line = fmt.Sprintf("%s  %d command(s) only, nothing to restore", r.Stamp, r.Entries)
			}
			if r.RestoreOf != "" {
				line += "  (restore of " + r.RestoreOf + ")"
			}
			fmt.Fprintln(stdout, line)
		}
		fmt.Fprintln(stdout, "Undo one: orai setup --restore <stamp> (--dry-run first shows what it would do).")
		return 0, nil
	}
	dry := o.flag("dry-run")
	steps, stamp, err := backup.Restore(located, o.get("restore"), version.String(), dry)
	var unknown *backup.UnknownRun
	if errors.As(err, &unknown) {
		return exitUsage, usagef("%v", err)
	}
	if err != nil {
		backup.Print(stdout, steps, dry)
		return 1, err
	}
	backup.Print(stdout, steps, dry)
	switch {
	case dry:
		fmt.Fprintln(stdout, "Preview only. Run without --dry-run to restore.")
	case stamp != "":
		fmt.Fprintf(stdout, "What was there before is kept as %s (orai setup --restore %s undoes this).\n", stamp, stamp)
	}
	if backup.Skipped(steps) {
		return 1, nil
	}
	return 0, nil
}

func runRole(argv []string, stdout, stderr io.Writer) (int, error) {
	flags := map[string]bool{"fresh": false, "dry-run": false, "quiet": false, "q": false}
	return withProject(argv, flags, func(p *project.Project, o options) (int, error) {
		if len(o.args) != 1 {
			return exitUsage, usagef("usage: orai run <role> [--fresh] [--dry-run] [--quiet]")
		}
		return runtime.Launch(p, o.args[0], o.flag("fresh"), o.flag("dry-run"), o.flag("quiet") || o.flag("q"),
			stdout, stderr)
	})
}

// Diagnose is the full component list shown by `orai doctor` and `orai setup`.
func Diagnose(p *project.Project, deep bool) []doctor.Check {
	local := runtime.Diagnose(p)
	checks := append([]doctor.Check{}, local[:1]...)
	checks = append(checks, doctor.ToolChecks(p.Config.Providers())...)
	checks = append(checks, local[1:]...)
	checks = append(checks, shelf.Diagnose(p, deep)...)
	checks = append(checks, codegraph.Diagnose(p, deep)...)
	checks = append(checks, openspec.Diagnose(p, deep)...)
	checks = append(checks, roleenv.Check(p)...)
	checks = append(checks, docowners.Check(p))
	checks = append(checks, tools.PathCheck(p), upgrade.Check(p, version.String()))
	checks = append(checks, scaffold.Diagnose(p.Root), scaffold.OverlapCheck(p.Root))
	found := migrate.Find(p.Root)
	return append(migrate.Annotate(checks, found), migrate.Check(found))
}

func runDoctor(argv []string, stdout io.Writer) (int, error) {
	o, err := parse(argv, map[string]bool{"project": true, "deep": false, "json": false})
	if err != nil {
		return exitUsage, err
	}
	target := o.get("project")
	if target == "" {
		if target, err = os.Getwd(); err != nil {
			return 1, err
		}
	}
	deep := o.flag("deep")
	var checks []doctor.Check
	context := map[string]any{}
	header := "No Orai project here: " + target
	p, err := project.Load(target)
	var cfgErr *config.Error
	switch {
	case project.IsNotFound(err):
		checks = []doctor.Check{doctor.New("project", doctor.NotConfigured, err.Error(),
			"`orai setup` (add roles with --role NAME=PROVIDER; see `orai setup --help`)").WithCore()}
	case errors.As(err, &cfgErr):
		next := "Fix orai.toml; the message names the key"
		if located, lerr := project.Locate(target); lerr == nil {
			for _, l := range migrate.Find(located) {
				if l.Owner == "project" && l.Apply != nil {
					next += "; or `orai setup` converts it (" + l.Plan + "), keeping a backup"
				}
			}
		}
		checks = []doctor.Check{doctor.New("project", doctor.Blocked, err.Error(), next).WithCore()}
	case err != nil:
		return 1, err
	default:
		checks = Diagnose(p, deep)
		context = map[string]any{"project": p.Root, "deep": deep}
		header = "Orai project: " + p.Root
	}
	if o.flag("json") {
		return doctor.Report(stdout, checks, context), nil
	}
	fmt.Fprintf(stdout, "%s (orai %s)\n\n", header, version.String())
	code := doctor.Render(stdout, checks, true, "Status")
	fmt.Fprintln(stdout, "\nDetails as JSON: `orai doctor --json`. What each mark means: `orai doctor --help`.")
	return code, nil
}

func printJSON(out io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, string(data))
	return err
}

// isTerminal is a variable so tests can simulate an interactive terminal.
var isTerminal = func(r io.Reader) bool {
	file, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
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
			record, show, err := inboxOne(root, me, o.args[0], o.flag("again"))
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
				record, show, err := inboxOne(root, me, id, o.flag("again"))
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
				if err := printPeek(stdout, items); err != nil {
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
			if err := printDrained(stdout, result, limit); err != nil {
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
				return 0, printSent(stdout, "replied (deviation; the request stays open)", result, "")
			}
			return 0, printJSON(stdout, result)
		}
		result, err := root.Reply(me, o.args[0], body, o.get("kind"))
		if err != nil {
			return 1, retiredErr(p, err)
		}
		if !o.flag("json") {
			return 0, printSent(stdout, "replied", result, "")
		}
		return 0, printJSON(stdout, result)
	}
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

// runApply is `orai setup --apply`: the named doctor items only, without asking (#100).
func runApply(o options, stdout io.Writer) (int, error) {
	for _, other := range []string{"role", "preset", "branch", "local", "no-tools", "interactive", "no-interactive"} {
		if o.has(other) {
			return exitUsage, usagef("--apply runs alone: drop --%s", other)
		}
	}
	root := o.get("project")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = project.SetupTarget(cwd)
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return 1, err
	}
	if resolved, err := filepath.EvalSymlinks(root); err == nil {
		root = resolved
	}
	code, err := setup.ApplyIDs(root, version.String(), strings.Split(o.get("apply"), ","), migrate.Find(root),
		o.flag("dry-run"), o.flag("user-scope"), stdout)
	if code == exitUsage && err != nil {
		return exitUsage, usagef("%v", err)
	}
	return code, err
}

// runUninstall is `orai setup --uninstall`: setup in reverse, as one backup run.
func runUninstall(o options, stdout io.Writer) (int, error) {
	root := o.get("project")
	if root == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return 1, err
		}
		root = cwd
	}
	p, err := project.Load(root)
	if err != nil {
		return exitUsage, err
	}
	for _, name := range p.Config.RoleNames() {
		if runtime.Running(p, name) {
			return 1, fmt.Errorf("role %s is running; end its session first", name)
		}
	}
	actions := uninstall.Plan(p, o.flag("purge"))
	if len(actions) == 0 {
		fmt.Fprintln(stdout, "Nothing of Orai's to take out.")
		return 0, nil
	}
	if o.flag("dry-run") {
		for _, a := range actions {
			fmt.Fprintln(stdout, "  · Would: "+a.Description)
		}
		fmt.Fprintln(stdout, "Preview only. Run without --dry-run to apply; --restore undoes it.")
		return 0, nil
	}
	run := backup.New(p.Root, version.String())
	err = scaffold.ApplyRecorded(p.Root, actions, run, func(a scaffold.Action) { fmt.Fprintln(stdout, "  ✓ "+a.Description) })
	if closeErr := run.Close(); err == nil {
		err = closeErr
	}
	if run.Stamp != "" {
		fmt.Fprintf(stdout, "Kept as %s: `orai setup --restore %s` puts it back. orai.toml stays, so `orai setup` sets the project up again.\n", run.Stamp, run.Stamp)
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}
