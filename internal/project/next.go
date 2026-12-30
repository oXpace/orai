package project

import (
	"os"
	"regexp"
	"slices"
	"strings"
)

// Next writes the commands Orai names for its reader to run next, so that they reach the
// same target when pasted as printed (#235). The zero Next leaves a command as it is.
// Every hint goes through Command or Guidance; no caller adds an option itself.
type Next struct {
	// Project is the root to name with --project, set when the command ran on a project
	// other than the current folder's.
	Project string
	// User is set when the command acted as the user: message commands need --as user.
	User bool
}

// NextAt is the Next of a command given `--project explicit` ("" without one), which
// resolved to root. In that project's own folders the short command reaches it already.
func NextAt(explicit, root string) Next {
	if explicit == "" {
		return Next{}
	}
	if cwd, err := os.Getwd(); err == nil {
		if here, err := Locate(cwd); err == nil && here == root {
			return Next{}
		}
	}
	return Next{Project: root}
}

// messageCommands act on a mailbox and take --as.
var messageCommands = []string{"msg", "inbox", "send", "reply", "todo", "review"}

// Command is one command as printed, or alternatives joined with " | ".
func (n Next) Command(command string) string {
	if n.User {
		parts := strings.Split(command, " | ")
		for i, part := range parts {
			if words := strings.Fields(part); len(words) > 1 && words[0] == "orai" && slices.Contains(messageCommands, words[1]) {
				parts[i] = n.AsUser(part)
			}
		}
		command = strings.Join(parts, " | ")
	}
	return n.target(command)
}

// AsUser adds --as user to a command that needs it only for what it names, such as
// `orai read <message ID>`.
func (n Next) AsUser(command string) string {
	if !n.User || strings.HasSuffix(command, " --as user") {
		return command
	}
	return command + " --as user"
}

// Guidance is a sentence that names commands in backticks, or one that starts with a
// command. Words outside them are not commands.
func (n Next) Guidance(text string) string {
	if n.Project == "" {
		return text
	}
	if strings.HasPrefix(text, "orai ") {
		return n.target(text)
	}
	spans := strings.Split(text, "`")
	for i := 1; i < len(spans); i += 2 {
		spans[i] = n.target(spans[i])
	}
	return strings.Join(spans, "`")
}

// oraiCall is orai run with something after it. `orai job detach` takes its project from
// the job it runs in.
var oraiCall = regexp.MustCompile(`(^|[\s(])orai (job detach|--|[a-z0-9<])`)

func (n Next) target(text string) string {
	if n.Project == "" {
		return text
	}
	return oraiCall.ReplaceAllStringFunc(text, func(match string) string {
		if strings.HasSuffix(match, "job detach") || strings.HasSuffix(match, "--") {
			return match
		}
		return strings.Replace(match, "orai ", "orai --project "+ShellQuote(n.Project)+" ", 1)
	})
}

// ShellQuote quotes a word for POSIX shells.
func ShellQuote(word string) string {
	if word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./-_") == "" {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'"'"'`) + "'"
}
