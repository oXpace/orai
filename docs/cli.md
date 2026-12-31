<!-- Generated from internal/cli/commands.go: do not edit. Regenerate with `mise run gen`. -->

# Orai CLI

`orai --help`와 명령마다 `orai <명령> --help`가 출력하는 원문이다. 설명은 [운영 안내](operations.md)에 있다.

```text
usage: orai [--project PATH] <command> ...

Run Codex and Claude Code as role sessions with exact resume, notifications and
diagnostics. `orai <role>` is short for `orai run <role>`.

what agents use (inside role sessions or not):
  search <words or a question> [--also <other words>]... [--in docs,mail,code] [--limit N] [--json] [--as user]
                        Search the documents, your mailbox and the code graph at once
  read <ref>... [--json] [--as user]
                        Print a file's lines or a received/sent message
  inbox [ID...] [--again] [--json] [--as user]
  inbox --all [--limit N] [--json]
  inbox --open [--sent] [--kind K] [--thread T] [--before W] [--since W] [--stale D] [--limit N] [--why] [--json]
  inbox --close [--sent] (<ID>... | --before W [--since W] [--kind K] [--thread T] [--dry-run [--why]])
  inbox --settle --before W [--to <role>] [--thread T] [--dry-run] [--json]
  inbox --settle <old-ID> --superseded-by <new-ID> --reason TEXT [--dry-run] [--json]
  send <role|user>[,<role>...] [BODY | --body TEXT | --file PATH] [--kind K] [--thread T] [--json] [--as user]
  reply <ID> [BODY | --body TEXT | --file PATH] [--kind K | --deviation] [--json] [--as user]
  reply --thread <thread> [BODY | ...]   (the latest message received on that thread)
                        Messages between roles (outside one add --as user); `orai msg inbox|send|reply` is the same
  board [--json]
  board --changes [--json]
                        Where the work stands: open requests, what stalled, changes and jobs
  todo <role|user>[,<role>...] <change>[:<task>] [BODY | --body TEXT | --file PATH] [--follow-up D]
  todo <role|user>[,<role>...] --name <short name> (BODY | --body TEXT | --file PATH) [--follow-up D]
  todo accept|reject|block|done <ID> [BODY | --body TEXT | --file PATH]
  todo list [--all] [--json]
  todo --batch <file|-> [--json]
                        Hand work over; Orai writes the message format
  review <role|user> <change> [BODY | --body TEXT | --file PATH] [--commit REV] [--again <ID>] [--follow-up D]
  review <role|user> <change> --target <URL|path> [--revision R] [BODY ...] [--again <ID>] [--follow-up D]
  review <role|user> --name <short name> --target <URL|path> [--revision R] [BODY ...] [--again <ID>]
  review approve|changes <ID> [BODY | --body TEXT | --file PATH]
                        Ask for a review and give the verdict
  job run <task> [--timeout DURATION] [--wait-timeout DURATION] [--require-same-source] [--json] [-- ARGS...]
  job list [--json]
  job show <ID> [--json]
  job wait <ID> [--timeout DURATION] [--json]
  job cancel <ID> [--json]
  job detach [--log FILE] [--json] -- COMMAND [ARGS...]
                        Run a mise task as a job, one at a time per lane, and keep its result
  handoff [--work NAME] [BODY | --body TEXT | --file PATH]
  handoff --show [--work NAME] [--json]
  handoff --list [--json]
  handoff --close [--work NAME] [REASON]
                        Leave a short note to the role's next session, read or end it

setting up and operating:
  setup [--role NAME=PROVIDER[:WORKTREE] ... [--local]] [--preset NAME[:SLOT=ROLE,...]] [--branch NAME] [--dry-run] [--no-tools] [--interactive | --no-interactive]
  setup --backups | --restore STAMP [--dry-run]
  setup --apply ID[,ID...] [--user-scope] [--dry-run]
  setup --uninstall [--purge] [--dry-run]
                        Set up this project, or add roles to it (safe to re-run)
  upgrade [--now] [--tools] [--check | --dry-run]
                        Move Orai (and with --tools its tools) to the latest release, then set the project up
  run <role> [--fresh] [--dry-run] [--quiet]
  <role> ...
                        Start or exactly resume a role
  role rename <old> <new> [--dry-run]
  role remove <name> [--dry-run]
                        Carry what a renamed or removed role left (after editing orai.toml)
  status [role] [--json]
                        Role processes, delivery readiness, pending mail
  doctor [--deep] [--json]
                        Read-only diagnosis with next steps
  trace <message ID> [--json]
                        Follow one message: stored, delivered, notified, received, replied
  shelf init|recover|sync|refresh|check|stop
                        The optional QMD engine for docs search (meaning search)
  code init|sync|check
                        Code graph (CodeGraph) for the project and role worktrees

options:
  --project PATH        project directory (default: nearest orai.toml above the current directory)
  --version             print the version
  -h, --help            show this help; `orai <command> --help` explains one command
```

## orai search

```text
usage: orai search <words or a question> [--also <other words>]... [--in docs,mail,code] [--limit N] [--json] [--as user]

Search the project's documents, your own mailbox and the code graph at once, and print
what was found as text: where (path and line, message ID, symbol), the matching lines,
and the folder's declared purpose. Then open what you need with `orai read`.

  --in LIST     only these sources (comma-separated). Default: every source set up
                here. docs = the shelf folders in orai.toml, mail = your received and
                sent messages (a role session's own, or the user's with --as user),
                code = the code graph of this checkout
  --also TEXT   the same question in other words (repeatable). Documents are searched
                with every phrasing and the rankings fused, so a document several
                phrasings agree on comes first. Worth it when a docs line says
                "weak match"; mail and code use the first phrasing only
  --limit N     results per source (default 5)
  --json        machine-readable output

Each source gets a status line first. Documents use the built-in keyword search
(sections ranked by rare words, title and heading hits first). Where QMD is on and its
server cannot answer, that search stands in and the line says why and what fixes it;
an index that is behind its documents is noted too. Searching changes nothing: it receives no
message (messages not yet received are only counted; `orai inbox <ID>` receives one),
starts no server and syncs no index.

exit codes: 0 every source answered, 1 a source failed or fell back (results are still
printed), 2 usage error. An empty result does not show the thing is absent.
```

## orai read

```text
usage: orai read <ref>... [--json] [--as user]

Print what a search result points at.

  path                  a file in the project, numbered by line (the first 400 lines;
                        give a range for more)
  path:N                80 lines from line N
  path:N-M              lines N to M
  <collection>/<path>   a shelf name, as the MCP server shows it, works too
  <message ID>          a message you already received or sent: header and body.
                        A message not received yet is not shown; `orai inbox <ID>`
                        receives it (once)

Paths are taken from the current folder first, then from the project folder, and
must stay inside the project. Reading changes nothing.
```

## orai msg

```text
usage: orai inbox [ID...] [--again] [--json] [--as user]
       orai inbox --all [--limit N] [--json]
       orai inbox --open [--sent] [--kind K] [--thread T] [--before W] [--since W] [--stale D] [--limit N] [--why] [--json]
       orai inbox --close [--sent] (<ID>... | --before W [--since W] [--kind K] [--thread T] [--dry-run [--why]])
       orai inbox --settle --before W [--to <role>] [--thread T] [--dry-run] [--json]
       orai inbox --settle <old-ID> --superseded-by <new-ID> --reason TEXT [--dry-run] [--json]
       orai send <role|user>[,<role>...] [BODY | --body TEXT | --file PATH] [--kind K] [--thread T] [--json] [--as user]
       orai reply <ID> [BODY | --body TEXT | --file PATH] [--kind K | --deviation] [--json] [--as user]
       orai reply --thread <thread> [BODY | ...]   (the latest message received on that thread)

Messages between roles. `orai msg inbox|send|reply` is the same command.
Inside a role session the sender is that role. Outside one (your own terminal), add
--as user. The body is the argument after the recipient or ID (- reads it from
stdin), --body, --file, or piped stdin; it is sent as written, never run.

  inbox                 list pending messages, headers only (ID, from, kind, thread,
                        subject), without receiving them: they stay pending until opened
                        by ID. --headers and --peek are the same
  inbox ID              receive one message with its whole body; read it to the end
                        before acting on it. If it was already received (for
                        example by an earlier `orai inbox --all`), only its header and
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
  --kind K              one of: brainstorm, review_request, review_response, question, answer, decision, status, todo
  --json                print the full record as JSON (for scripts); text otherwise

A long body: pipe it in with a quoted heredoc, so the shell changes nothing in it:
  orai reply <ID> <<'EOF'
  ...Markdown...
  EOF
A message to yourself (a note to keep, such as `orai todo <your role> --name ...`) is
filed as already received: no notification, nothing pending.

Output is text: each message as `orai read` shows one, and one line per send or reply.
```

## orai board

```text
usage: orai board [--json] [--project PATH]
       orai board --changes [--json] [--project PATH]

Where the project's work stands, read from what is already on disk. It receives,
closes and sends nothing and keeps no state. Groups with nothing to show are left out:

  내 차례         what waits for you (the role in a role session, else the user): new
                  messages, the requests you received and have not closed, and the
                  works you left an open handoff on
  멈춘 것         requests others hold that may not move, with the facts (its role is not
                  running, suspended, or had its last turn cut; announced 10 minutes ago
                  and not received; past its deadline; 막힘; accepted, then no answer for
                  a day) and one command to run next
  기다리는 요청   the other open requests, of every role and the user
  변경            with [integrations.openspec], the active changes in each role's worktree
                  with checked/total tasks; 보관 전 = every task checked, not archived;
                  과제 없음 = OpenSpec finds no task to count, which is not done
  job             running and waiting jobs, and the last 3 that failed within 24 hours

Requests are judged as each recipient's orai inbox --open does, oldest first. Of a
request only its ID, kind, sender, recipient, thread, status and time are shown, never
its subject or body. A group shows 10 entries, then how many more and the command that
lists them. What cannot be read shows as 확인 못 함 with the reason, not as none.

  --changes   only 변경, every change
  --json      everything as JSON, not cut to 10: me, mine (new, requests, handoffs), stalled,
              waiting, changes, jobs, unknown (what could not be read)
```

## orai todo

```text
usage: orai todo <role|user>[,<role>...] <change>[:<task>] [BODY | --body TEXT | --file PATH] [--follow-up D]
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
After done, documents this work left unchecked are named too (see `orai review --help`).
BODY - reads the body from stdin (a quoted heredoc). Outside a role session add --as user.
The answers are status messages whose second line
is 상태: 수락|반려|막힘|완료. `orai send --kind todo` still works, and is the way to
reach a role named like an action here (list, accept, reject, block, done).
```

## orai review

```text
usage: orai review <role|user> <change> [BODY | --body TEXT | --file PATH] [--commit REV] [--again <ID>] [--follow-up D]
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
`orai send --kind review_request`.
```

## orai job

```text
usage: orai job run <task> [--timeout DURATION] [--wait-timeout DURATION] [--require-same-source] [--json] [-- ARGS...]
       orai job list [--json]
       orai job show <ID> [--json]
       orai job wait <ID> [--timeout DURATION] [--json]
       orai job cancel <ID> [--json]
       orai job detach [--log FILE] [--json] -- COMMAND [ARGS...]

Run a mise task of this worktree as a job: one job at a time for the whole project
(every worktree) unless orai.toml declares lanes, so tests and builds of different roles
do not collide, and the result is kept with the code it ran on so other roles can read
it.

  run <task>            run exactly that task (and what it depends on) from the mise
                        tasks of the current folder, then wait until it ends. No
                        patterns or several tasks. Another running job is waited for,
                        as long as it is alive or within its limit
  -- ARGS...            pass everything after -- to the task unchanged (mise run <task>
                        -- ARGS); the job records them
  --timeout D           limit of the run itself (default 60m), e.g. 10m; with wait, of
                        the waiting
  --wait-timeout D      give up waiting for the slot after D (default: no limit)
  --require-same-source
                        end without running the task when the code at the start is
                        not the code when it was asked for (HEAD or files changed
                        while it waited): result source_mismatch. Without it the job
                        runs on the code as it is then and records that it changed
  list                  every job of the project and its result; a waiting job says
                        why ([waiting: ...])
  show <ID>             one job: result, summary, the end of its log, whether its
                        worktree still holds the same code, the resources it took,
                        and while it waits, why: waiting_reason lane, worktree,
                        resource, yield or stale, and waiting_on (the lane or
                        resource, the job and pid holding it)
  wait <ID>             wait until a job someone already started ends, whatever its
                        result; one that has ended returns at once. Prints the result
                        line and exits as run does. After --timeout D (default 60m) it
                        stops waiting with exit 124, says where the job stands and
                        leaves it running. Use this, not a loop that looks for words in
                        the output
  cancel <ID>           end a waiting or running job: the task's whole process group
                        gets TERM, then KILL after 10s. Waits for the job to end
  detach -- COMMAND     inside a job's task only: start COMMAND without the job's slot,
                        for what must outlive the job (an emulator, a server). It runs
                        in a session of its own without input, cancel and the limit
                        leave it running, and the command returns at once with its
                        pid. Anything else the task leaves running keeps the slot,
                        and the next job waits for it
  --log FILE            where the detached command's output goes (default
                        .orai/jobs/<ID>/detached.log)

results: passed (exit 0), failed, changed (the code changed while it ran), timeout,
wait_timeout, interrupted, cancelled, source_mismatch, error (exit 1). A long job outlives a tool's time limit: run
it with the calling tool's background execution. Records stay in .orai/jobs.
Send the job ID with `orai send` or `orai reply` to share a result.

lanes, resources and summary, in orai.toml (orai.local.toml may change them for this
computer):
  [jobs]
  summary = "job-summary"      # a mise task run after each job (30s limit) with
                               # ORAI_JOB_ID, ORAI_JOB_TASK, ORAI_JOB_STATUS, ORAI_JOB_LOG,
                               # ORAI_JOB_FILES, ORAI_JOB_RECORD (job.json), ORAI_JOB_CWD,
                               # ORAI_JOB_STARTED_AT; its first 30 lines are kept as the
                               # summary. Its failure is shown and never changes the result
  collect = ["build/test-results/**/*.xml"]   # files the task made or changed (from its folder,
                               # ** for any folders), copied to .orai/jobs/<ID>/files
                               # before the slots are let go, so the next job cannot
                               # overwrite them first (1000 files, 64MiB)
  [jobs.lanes.build]
  slots = 2                    # jobs of this lane that run at once, one per worktree
  tasks = ["test", "build"]    # the tasks of this lane (a task is in one lane)
  [jobs.lanes.device]
  tasks = ["test-android-ui"]  # slots = 1
  Tasks no lane names run in the lane "default" (one slot unless
  [jobs.lanes.default] says slots). Lanes do not wait for each other.
  [jobs.resources.gradle]
  slots = 1                    # shared by every lane and worktree of the project
  [jobs.resources.android-device]
  values = ["emulator-5554", "emulator-5556"]   # one slot per value; the task reads
                               # the one it took from ORAI_RESOURCE_ANDROID_DEVICE
  [jobs.tasks.test-android-ui]
  requires = ["gradle", "android-device"]
  A task starts only when it holds its lane's slot and a slot of every resource it
  requires; while it waits it holds none of them. A job that has waited yield_after
  ([jobs] yield_after, default "2m") keeps the resources it requires from younger
  jobs, which go on only with other resources. Order is otherwise not guaranteed.
  The task's children inherit every slot it holds (ORAI_JOB_SLOT lists the files).
  A child that closes them (Python's close_fds=True) holds nothing: the job warns of
  what it left running and records it (leftover).

memory, in orai.local.toml (this computer):
  [jobs.tasks.test-android-ui]
  memory = "8GiB"              # expected use; reserved while it runs (orai.toml is fine)
  [jobs.budget]
  memory = "12GiB"             # jobs that declare memory start only while the running
                               # ones' sum and theirs fit; a task asking more fails at once
  pause_on_memory_pressure = true   # and wait under system memory pressure: at warn
                               # (macOS 2; Linux PSI some avg10 from 10%) while another
                               # job of this project reserves memory, at critical (macOS
                               # 4; PSI from 40%) always. Running jobs are never stopped
```

## orai handoff

```text
usage: orai handoff [--work NAME] [BODY | --body TEXT | --file PATH]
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
```

## orai setup

```text
usage: orai setup [--role NAME=PROVIDER[:WORKTREE] ... [--local]] [--preset NAME[:SLOT=ROLE,...]]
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
  Proceed; Cancel or Ctrl-D changes nothing (exit 1). If orai.toml or orai.local.toml
  changed while it asked, setup changes nothing and stops (exit 1): run it again.
  Without a terminal (an agent, CI, a role session) setup takes every default without
  asking, so both give the same result.
  --interactive         ask even when setup cannot tell a person is there (stdin must be
                        a terminal; otherwise exit 2 before reading anything)
  --no-interactive      never ask

non-interactive clean-up:
  --apply ID,...        apply exactly these of what `orai doctor` reports, without asking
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
  error names the file. `orai doctor` (project) lists what the local file sets, and
  `orai status` shows each role's settings in effect.
  setup never writes orai.local.toml except to add a role with --local, and never
  changes what orai.toml already says.

jobs: lanes, resources and the summary task are in `orai job --help`.

documents that describe code (orai.toml only):
  [docs.owners]
  "internal/cli/**" = ["docs/operations.md#Setup", "README.md"]
  Each key is a git path pattern from the project folder, each value the documents
  that describe what it matches: a file, or one section of it as FILE#HEADING (the
  heading or its GitHub anchor; subsections belong to it). A section counts as updated
  only when its own text changed. `orai doctor` (docs.stale) names a document whose
  paths changed, in commits or uncommitted, since the document last did. It is advice
  only. It clears once the document is committed again, or once a commit message ends
  with a line that says it was read and needs no correction:
      git commit --trailer 'Docs-Checked: docs/operations.md#Setup'
  A record of the file covers all its sections.
  [docs]
  ignore = ["**/*_test.go"]     # changes to these files ask nothing of a document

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
  lifecycle block in it (orai-report: a role session reports finished work;
  orai-docs: before archiving, update what docs.stale names; taken out when a linked
  preset gives these actions), and
  runs `openspec init --tools claude,codex --scope global` when the project or this
  computer lacks it: OpenSpec's skills go to ~/.claude/skills and ~/.agents/skills. A
  project that keeps OpenSpec's skills in the repository (or says skillsScope: project)
  keeps them: setup only makes missing openspec folders there. Role sessions get OPENSPEC_TELEMETRY=0 unless the table says telemetry = true. Remove the
  table to opt out.

code graph:
  With [integrations.codegraph], role sessions and the codegraph server they get run
  with CODEGRAPH_TELEMETRY=0 unless the table says telemetry = true. A CodeGraph daemon
  already running keeps the setting it started with until it restarts.
```

## orai upgrade

```text
usage: orai upgrade [--now] [--tools] [--check | --dry-run] [--project PATH]

Move Orai to the latest release and set the project up with it: one command for
`mise upgrade github:oXpace/orai`, the new orai's `orai setup` and its diagnosis.
mise.toml keeps saying latest; the release before stays installed for 24 hours, so
`mise use -g github:oXpace/orai@<version>` goes back at once.

  --now                 take a release mise still holds (it waits 24 hours after a
                        release by default): --minimum-release-age 0s
  --tools               also upgrade the tools Orai uses that the global mise config
                        holds under a name Orai knows (OpenSpec, CodeGraph, QMD;
                        one it does not find is named), then `openspec update` for
                        OpenSpec's skills. The next setup reindexes a graph CodeGraph asks for
  --check               only say whether an upgrade is available (exit 1 when one is)
  --dry-run             show what mise would upgrade; change nothing

A mise file that pins an exact Orai version is left alone (`mise use github:oXpace/orai`
follows the latest again). `orai doctor` (orai.version) says when a newer release is out:
it asks GitHub at most once a day, never inside a role session, and not at all with
ORAI_NO_UPDATE_CHECK set.
```

## orai run

```text
usage: orai run <role> [--fresh] [--dry-run] [--quiet] [--project PATH]
       orai <role> ...

Start a role in this terminal, resuming exactly the conversation Orai captured for it.

  --fresh               start a new conversation (the old one stays with the provider)
  --dry-run             print the command, paths and mailbox; start nothing
  -q, --quiet           no summary at start and end; warnings and errors still show

Orai prints to stderr: three lines at start, and at exit how to continue, with a
warning only if something went wrong. Color follows the terminal and NO_COLOR.
```

## orai role

```text
usage: orai role rename <old> <new> [--dry-run]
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
`orai doctor` (roles.leftover) lists what removed or renamed roles left.
```

## orai status

```text
usage: orai status [role] [--json] [--project PATH]

Prints each role's session state as a table to read (one role when named). A role stopped
with Ctrl+Z in its terminal shows 일시정지: it holds the role but answers nothing and
receives no notification (run fg there). Open requests and OpenSpec changes are in
`orai board`.

--json prints JSON instead (for scripts; a list, with one entry when a role is named): the settings in effect (provider, worktree, model, effort)
and which of them orai.local.toml set ("local"; "." means the whole role), whether it
is running, its saved session, whether notifications can be delivered, the last
delivery error, pending mail, and with QMD its part in keeping the index in step
("autosync": looking, standing by, off). "suspended": true marks a running role whose
session is stopped (Ctrl+Z).
```

## orai doctor

```text
usage: orai doctor [--deep] [--json] [--project PATH]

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
shelf.engine) say that `orai setup` settles it.

hook.codex asks Codex (codex app-server, read-only, up to 5 seconds) whether it
trusts the Orai hook, only when a Codex role has run on this computer.
guide.<role> compares each role guide with its upstream branch as of the last
fetch; orai never fetches.
openspec.schema and openspec.lifecycle appear when openspec/config.yaml names a schema
of its own or links presets: a schema OpenSpec cannot find, presets it cannot read,
and changes that Orai's lifecycle actions do not reach. --deep also validates
openspec/schemas.
docs.stale names documents, or sections of them, whose [docs.owners] paths changed after they were last
updated or checked (git history and uncommitted changes), patterns that match no file,
and documents or headings it cannot compare; it never changes the exit code. A document that needs
no correction is recorded as checked by a `Docs-Checked: <document>` line in the last
paragraph of a commit message. In a role's worktree it compares that worktree.

What --deep verifies is set in orai.toml:
  [integrations.shelf.smoke]      lex / vec: two queries; expect: the document
                                 (path from the project folder) both must return
  [integrations.codegraph]       smoke_symbol: a symbol the index must contain
Without them, --deep only checks that searches return something.
```

## orai trace

```text
usage: orai trace <message ID> [--json]

Follow one message through the evidence already on disk: it changes nothing, retries
nothing and infers nothing it has no record of (AMQ `amq trace`).

  적재   the sender's copy in outbox/sent and its header (from, to, kind, thread)
  배달   each recipient's copy: not yet received (inbox/new), received (inbox/cur), dlq
  알림   each recipient's notified ledger (.orai/roles/<role>.notified.jsonl): when,
         by which provider, process and run (nonce) the ID was announced
  수신   each recipient's drained receipt
  회신   messages whose refs name this one, in any mailbox

Only headers of other mailboxes are read; no body is shown. Each step says evidence,
no_evidence or error, and what to do next when there is none. A message with no
evidence at all still prints the result and where it looked (mailbox root, mailboxes,
folders), then exits 3: not found there is not the same as never sent.

  --json   schema orai/trace/v1
```

## orai shelf

```text
usage: orai shelf init|recover|sync|refresh|check|stop [--project PATH]

The shelf makes this project's Markdown documents searchable with `orai search`.
The standard engine is the built-in keyword search: nothing to install, start or sync,
and the commands here are not needed.

They run QMD, the optional engine for meaning search, where it is on: orai.toml says
engine = "qmd", or names no engine and this computer has an index from Orai 0.6 or
earlier. engine = "builtin" turns it off (then `orai shelf stop`). With QMD, role
sessions also reach the shelf as the MCP server `shelf`, the index lives in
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
  With QMD on, `orai setup` does step 3 for you.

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
  embed_model = "hf:..."        read by the first `orai shelf init` only
  [integrations.shelf.smoke]    lex, vec, expect: a query pair and the document (path
                                from the project folder) they must return, checked by
                                `orai doctor --deep`
  [integrations.shelf.context]  what the documents under a folder are for, one line per
  "docs/adr" = "..."            folder (path from the project folder; "." is everything).
                                Search results carry it as `context`, so a reader can tell
                                a decision record from a spec before opening either. It
                                does not change what is found. After changing it:
                                orai shelf recover (no stop, nothing is re-indexed).
                                Once the table exists the index holds exactly what it
                                declares; without it Orai leaves contexts alone

reading results:
  A result names a document as <collection>/<path inside it>; the collection's folder
  is in orai.toml. Not every client hands its model the whole result (context, snippet,
  or the text a `get` returns), so find with the shelf, then read the file itself.
  What each provider was seen to pass on: https://github.com/oXpace/orai/blob/trunk/docs/compatibility.md

outside role sessions (a desktop app, a plain claude or codex):
  Role sessions are connected by Orai. Anything else reads the project's own MCP
  settings, so write the server there under the name `shelf`:
    .codex/config.toml    [mcp_servers.shelf]
                          url = "http://127.0.0.1:<port>/mcp"
    Claude Code           claude mcp add --transport http --scope project shelf <url>
  `orai doctor` (shelf.registration) prints the exact address and checks that what
  those files say still matches it.

More: https://github.com/oXpace/orai/blob/trunk/docs/operations.md
```

## orai code

```text
usage: orai code init|sync|check [--project PATH]

The code graph lets `orai search` and role sessions find symbols, their source and
who calls them. The engine is CodeGraph (installed separately); Orai builds and syncs
the graph for the project folder and for every role worktree, and connects role
sessions to it as the MCP server `codegraph`, served from the role's own checkout.

  init      build the graph where it is missing (the project folder, role worktrees and
            the worktree you are in). A missing graph is a copy of the closest one in
            the repository (fewest differing files; ties go to the main checkout),
            brought up to date with codegraph sync; with none, it is built from scratch.
            A graph CodeGraph asks to rebuild (after an upgrade, or an unfinished
            index) is rebuilt (codegraph index); orai setup does the same.
            In a worktree a session made for itself, pass that worktree as
            projectPath to the codegraph tools: the role's server answers for it then
  sync      bring the built graphs up to date with the files
  check     diagnose the code graph, including a symbol lookup

While a role session runs, its codegraph server watches the files and syncs by
itself; `orai code sync` is for searches outside sessions.

first time:
  1. mise use -g codegraph   (orai setup installs it when missing)
  2. [integrations.codegraph] in orai.toml (smoke_symbol = "<a symbol>" lets
     `orai code check` and `orai doctor --deep` verify lookups)
  3. orai code init      (`orai setup` does this too)

Orai never runs `codegraph install` or changes global agent settings.
```
