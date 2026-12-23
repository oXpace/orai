package cli

import (
	"strings"
)

// commandDoc is one public command: the single source of `orai --help`, `orai
// <command> --help` and docs/cli.md. The top-level lines come from the usage block
// (the first paragraph) of help, so a usage change shows up everywhere at once.
type commandDoc struct {
	name    string
	group   string // groupAgents or groupOperate
	summary string // one line under the usage lines in `orai --help`
	help    string // what `orai <name> --help` prints
}

const (
	groupAgents  = "what agents use (inside role sessions or not):"
	groupOperate = "setting up and operating:"
)

// msgAliases print and run as `orai msg <alias>`.
var msgAliases = []string{"inbox", "send", "reply"}

var commandTable = []commandDoc{
	{"search", groupAgents, "Search the documents, your mailbox and the code graph at once", searchHelp},
	{"read", groupAgents, "Print a file's lines or a received/sent message", readHelp},
	{"msg", groupAgents, "Messages between roles (outside one add --as user); `orai msg inbox|send|reply` is the same", msgHelp},
	{"board", groupAgents, "Where the work stands: open requests, what stalled, changes and jobs", boardHelp},
	{"todo", groupAgents, "Hand work over; Orai writes the message format", todoHelp},
	{"review", groupAgents, "Ask for a review and give the verdict", reviewHelp},
	{"job", groupAgents, "Run a mise task as a job, one at a time per lane, and keep its result", jobHelp},
	{"handoff", groupAgents, "Leave a short note to the role's next session, read or end it", handoffHelp},
	{"setup", groupOperate, "Set up this project, or add roles to it (safe to re-run)", setupHelp},
	{"upgrade", groupOperate, "Move Orai (and with --tools its tools) to the latest release, then set the project up", upgradeHelp},
	{"run", groupOperate, "Start or exactly resume a role", runHelp},
	{"role", groupOperate, "Carry what a renamed or removed role left (after editing orai.toml)", roleHelp},
	{"status", groupOperate, "Role processes, delivery readiness, pending mail", statusHelp},
	{"doctor", groupOperate, "Read-only diagnosis with next steps", doctorHelp},
	{"trace", groupOperate, "Follow one message: stored, delivered, notified, received, replied", traceHelp},
	{"shelf", groupOperate, "The optional QMD engine for docs search (meaning search)", shelfHelp},
	{"code", groupOperate, "Code graph (CodeGraph) for the project and role worktrees", codeHelp},
}

// hiddenCommands are run by hooks and MCP clients, not people.
var hiddenCommands = []string{"_capture", "_channel"}

var (
	commands    = buildCommands()
	commandHelp = buildCommandHelp()
	help        = renderHelp()
)

func buildCommands() map[string]bool {
	out := map[string]bool{"help": true, "version": true}
	for _, c := range commandTable {
		out[c.name] = true
	}
	for _, name := range append(append([]string{}, msgAliases...), hiddenCommands...) {
		out[name] = true
	}
	return out
}

func buildCommandHelp() map[string]string {
	out := map[string]string{}
	for _, c := range commandTable {
		out[c.name] = c.help
	}
	for _, alias := range msgAliases {
		out[alias] = msgHelp
	}
	return out
}

// usageBlock is the first paragraph of a command help: its usage lines.
func usageBlock(text string) string {
	block, _, _ := strings.Cut(text, "\n\n")
	return block
}

// usageLines turns a usage block into the lines `orai --help` shows: without
// "usage: orai ", the global [--project PATH], and continuation indentation.
func usageLines(text string) []string {
	var out []string
	for _, line := range strings.Split(usageBlock(text), "\n") {
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "usage:")
		line = strings.TrimSpace(line)
		line = strings.TrimPrefix(line, "orai ")
		line = strings.ReplaceAll(line, " [--project PATH]", "")
		line = strings.TrimSpace(strings.ReplaceAll(line, "[--project PATH]", ""))
		if line == "" {
			continue
		}
		if len(out) > 0 && strings.HasPrefix(line, "[") {
			// a wrapped usage line continues the one above
			out[len(out)-1] += " " + line
			continue
		}
		out = append(out, line)
	}
	return out
}

func renderHelp() string {
	var b strings.Builder
	b.WriteString("usage: orai [--project PATH] <command> ...\n\n")
	b.WriteString("Run Codex and Claude Code as role sessions with exact resume, notifications and\n")
	b.WriteString("diagnostics. `orai <role>` is short for `orai run <role>`.\n")
	for _, group := range []string{groupAgents, groupOperate} {
		b.WriteString("\n" + group + "\n")
		for _, c := range commandTable {
			if c.group != group {
				continue
			}
			for _, line := range usageLines(c.help) {
				b.WriteString("  " + line + "\n")
			}
			b.WriteString("                        " + c.summary + "\n")
		}
	}
	b.WriteString(`
options:
  --project PATH        project directory (default: nearest orai.toml above the current directory)
  --version             print the version
  -h, --help            show this help; ` + "`orai <command> --help`" + ` explains one command
`)
	return b.String()
}

// cliReference is docs/cli.md: the same help, generated so it cannot drift.
func cliReference() string {
	var b strings.Builder
	b.WriteString("<!-- Generated from internal/cli/commands.go: do not edit. Regenerate with `mise run gen`. -->\n\n")
	b.WriteString("# Orai CLI\n\n")
	b.WriteString("`orai --help`와 명령마다 `orai <명령> --help`가 출력하는 원문이다. 설명은 [운영 안내](operations.md)에 있다.\n\n")
	b.WriteString("```text\n" + help + "```\n")
	for _, c := range commandTable {
		b.WriteString("\n## orai " + c.name + "\n\n")
		b.WriteString("```text\n" + c.help)
		if !strings.HasSuffix(c.help, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("```\n")
	}
	return b.String()
}
