// Package doctor is the read-only, per-component diagnosis model: explicit states and
// safe next actions, rendered for people (Render) or as JSON (Report).
package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/proc"
	"github.com/oXpace/orai/internal/style"
)

const (
	Healthy       = "healthy"
	Degraded      = "degraded"
	NotReady      = "not-ready"
	Blocked       = "blocked"
	NotConfigured = "not-configured"
	Unsupported   = "unsupported"
	// NotChecked: deliberately not exercised in this mode (e.g. model-loading search
	// without --deep). Visible, never counted as verified, and not a problem either.
	NotChecked = "not-checked"
)

const (
	ExitOK       = 0
	ExitDegraded = 1
	ExitBlocked  = 3
)

// DocsURL is where messages point for long-form guidance. A project that uses Orai does
// not carry Orai's docs, so a bare "docs/operations.md" would name a file it lacks.
const DocsURL = "https://github.com/oXpace/orai/blob/trunk/docs"

// Mise specs of the tools Orai installs into the user's global mise config (`mise use
// -g`, version left out so it follows the latest): binaries that do not live inside a
// Node version. Codex and Claude Code are the user's to install.
const (
	SpecOpenSpec  = "github:Fission-AI/OpenSpec"
	SpecCodegraph = "codegraph"
	SpecQMD       = "npm:@tobilu/qmd[node=24]"
)

// Install hints are commands a person can run, not pointers to a document.
const (
	InstallCodex     = "Install Codex CLI (Orai does not install it), then `codex login`"
	InstallClaude    = "Install Claude Code (Orai does not install it), then `claude auth login`"
	InstallQMD       = "`orai setup` installs QMD (`mise use -g '" + SpecQMD + "'`). Or set `engine = \"builtin\"` under [integrations.shelf] to use the built-in keyword search"
	InstallCodegraph = "`orai setup` installs CodeGraph (`mise use -g " + SpecCodegraph + "`). Or remove [integrations.codegraph] from orai.toml to opt out"
	InstallOpenSpec  = "`orai setup` installs OpenSpec (`mise use -g " + SpecOpenSpec + "`). Or remove [integrations.openspec] from orai.toml to opt out"
	// CannotRun is the next step when a tool is installed but fails to start. The usual
	// cause in a fresh shell: an npm-installed tool whose `node` is not on PATH.
	CannotRun = "Run `%s --version` in this shell. If it fails, the tool is installed but cannot start: an `npm -g` copy needs its Node on PATH; `orai doctor` (install.path) names such copies"
	// Supported names the page listing the versions each tool was verified with.
	Supported = DocsURL + "/compatibility.md"
)

type Check struct {
	Component  string         `json:"component"`
	Status     string         `json:"status"`
	Reason     string         `json:"reason"`
	NextAction string         `json:"next_action,omitempty"`
	Core       bool           `json:"core"`
	Detail     map[string]any `json:"detail,omitempty"`
	CheckedAt  string         `json:"checked_at"`
}

func Now() string { return time.Now().UTC().Format("2006-01-02T15:04:05+00:00") }

// New builds a check stamped with the current time.
func New(component, status, reason, next string) Check {
	return Check{Component: component, Status: status, Reason: reason, NextAction: next, CheckedAt: Now()}
}

func (c Check) WithCore() Check                        { c.Core = true; return c }
func (c Check) WithDetail(detail map[string]any) Check { c.Detail = detail; return c }

// Reword passes every check's next step through reword.
func Reword(checks []Check, reword func(string) string) []Check {
	for i, c := range checks {
		checks[i].NextAction = reword(c.NextAction)
	}
	return checks
}

// WithDefaultSteps gives a problem that names no next step the one Render shows, so that
// it can be reworded too. JSON leaves it out.
func WithDefaultSteps(checks []Check) []Check {
	for i, c := range checks {
		if c.NextAction == "" && needsAction(c) {
			checks[i].NextAction = noFix
		}
	}
	return checks
}

// noFix is the next step of a problem that names none.
const noFix = "No automatic fix is known. The reason above is the tool's own error; `orai doctor --json` has the details"

// Overall folds component states into one status and exit code.
func Overall(checks []Check) (string, int) {
	for _, c := range checks {
		if c.Core && (c.Status == Blocked || c.Status == Unsupported) {
			return Blocked, ExitBlocked
		}
	}
	for _, c := range checks {
		if c.Core && c.Status == NotConfigured {
			return NotConfigured, ExitDegraded // nothing project-specific was verified
		}
	}
	for _, c := range checks {
		switch c.Status {
		case Blocked, Degraded, NotReady, Unsupported:
			return Degraded, ExitDegraded
		}
	}
	return Healthy, ExitOK
}

// Report writes the JSON report and returns the exit code.
func Report(w io.Writer, checks []Check, context map[string]any) int {
	status, code := Overall(checks)
	out := map[string]any{"status": status, "checked_at": Now(), "checks": checks}
	for key, value := range context {
		out[key] = value
	}
	data, _ := json.MarshalIndent(out, "", "  ")
	fmt.Fprintln(w, string(data))
	return code
}

var marks = map[string]string{
	Healthy: "✓", Degraded: "!", NotReady: "!", Blocked: "✗", Unsupported: "✗", NotConfigured: "-", NotChecked: "·",
}

// markColors color each status's mark: green for fine, yellow to look at, red when it
// cannot work, dim for what is not a problem.
var markColors = map[string]string{
	Healthy: style.Green, Degraded: style.Yellow, NotReady: style.Yellow, Blocked: style.Red, Unsupported: style.Red,
	NotConfigured: style.Dim, NotChecked: style.Dim,
}

// needsAction reports whether a check is something to fix, as opposed to a state that
// is fine to leave (an integration that is not configured, a search not exercised).
func needsAction(c Check) bool {
	switch c.Status {
	case Blocked, Degraded, NotReady, Unsupported:
		return true
	}
	return c.Core && c.Status == NotConfigured
}

// Render writes the report for a person: one line per component (problems only when
// all is false), the overall status under label, then what to do next in check order.
// It returns the same exit code as Report.
func Render(w io.Writer, checks []Check, all bool, label string) int {
	status, code := Overall(checks)
	color := style.Enabled(w)
	width := 0
	for _, c := range checks {
		if (all || needsAction(c)) && len(c.Component) > width {
			width = len(c.Component)
		}
	}
	for _, c := range checks {
		if !all && !needsAction(c) {
			continue
		}
		reason := c.Reason
		if c.Status != Healthy {
			reason = c.Status + ": " + reason
		}
		fmt.Fprintf(w, "  %s %s  %s\n", style.Paint(color, markColors[c.Status], marks[c.Status]),
			style.Paint(color, style.Bold, fmt.Sprintf("%-*s", width, c.Component)), reason)
	}
	if width > 0 {
		fmt.Fprintln(w)
	}
	// Every problem gets a step, so nothing marked as one is left without a way forward.
	var fixes, optional []Check
	for _, c := range checks {
		switch {
		case needsAction(c):
			if c.NextAction == "" {
				c.NextAction = noFix
			}
			fixes = append(fixes, c)
		case c.NextAction != "":
			optional = append(optional, c)
		}
	}
	summary := status
	if len(fixes) > 0 {
		summary += fmt.Sprintf(" (%d to fix)", len(fixes))
	}
	fmt.Fprintf(w, "%s: %s\n", label, style.Paint(color, markColors[status], summary))
	if len(fixes) > 0 {
		fmt.Fprintln(w, "\n"+style.Paint(color, style.Bold, "Next steps:"))
		for i, c := range fixes {
			fmt.Fprintf(w, "  %d. %s: %s\n", i+1, c.Component, c.NextAction)
		}
	}
	if len(optional) > 0 {
		fmt.Fprintln(w, "\n"+style.Paint(color, style.Dim, "Optional:"))
		for _, c := range optional {
			fmt.Fprintf(w, "  - %s: %s\n", c.Component, c.NextAction)
		}
	}
	return code
}

// outputLimit ends a tool that does not answer.
var outputLimit = 15 * time.Second

// Output runs argv and returns combined output; err is set when it cannot run.
func Output(argv ...string) (string, error) {
	var out bytes.Buffer
	err := proc.Run(outputLimit, func(cmd *exec.Cmd) { cmd.Stdout, cmd.Stderr = &out, &out }, argv...)
	if _, isExit := err.(*exec.ExitError); isExit {
		err = nil // help text on a non-zero exit is still help text
	}
	return out.String(), err
}

var semver = regexp.MustCompile(`\d+\.\d+\.\d+`)

// ClaudeTurnHooks is the first Claude Code with the Interrupt hook role sessions use.
const ClaudeTurnHooks = "2.1.335"

// CodexResumeRoots is the first Codex that restores a resumed thread's saved workspace
// roots, so a resume no longer passes --add-dir.
const CodexResumeRoots = "0.178.0"

// AtLeast compares dotted versions numerically; an unreadable version passes, since
// nothing then says it is too old.
func AtLeast(version, min string) bool {
	if !semver.MatchString(version) {
		return true
	}
	a, b := strings.Split(semver.FindString(version), "."), strings.Split(min, ".")
	for i := range b {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return true
}

func VersionOf(binary string) string {
	out, _ := Output(binary, "--version")
	return semver.FindString(out)
}

// Requirement is a help invocation and the flags Orai relies on from it.
type Requirement struct {
	Argv    []string
	Needles []string
}

// Tool checks presence, version and required flags from the installed binary's help.
func Tool(component, binary string, core bool, reqs []Requirement, installHint, note string) Check {
	path, err := exec.LookPath(binary)
	if err != nil {
		c := New(component, Blocked, binary+" is not on PATH", installHint)
		c.Core = core
		return c
	}
	detail := map[string]any{"path": path, "version": VersionOf(binary)}
	var missing []string
	for _, req := range reqs {
		text, err := Output(req.Argv...)
		if err != nil {
			c := New(component, Blocked, fmt.Sprintf("`%s` failed: %v", strings.Join(req.Argv, " "), err),
				fmt.Sprintf(CannotRun, binary))
			c.Core, c.Detail = core, detail
			return c
		}
		label := strings.Join(req.Argv[1:len(req.Argv)-1], " ")
		if label == "" {
			label = binary
		}
		for _, needle := range req.Needles {
			if !strings.Contains(text, needle) {
				missing = append(missing, label+" "+needle)
			}
		}
	}
	if len(missing) > 0 {
		c := New(component, Unsupported, "installed version lacks: "+strings.Join(missing, ", "),
			"Upgrade "+binary+" to a version listed at "+Supported)
		c.Core, c.Detail = core, detail
		return c
	}
	if note != "" {
		detail["note"] = note
	}
	c := New(component, Healthy, "required capabilities present", "")
	c.Core, c.Detail = core, detail
	return c
}

// Account diagnoses login separately from installation: a working binary may still be
// signed out.
func Account(component string, argv []string, signedIn func(string) bool, hint string) Check {
	if _, err := exec.LookPath(argv[0]); err != nil {
		return New(component, NotReady, argv[0]+" is not installed; login not checked",
			"After installing "+argv[0]+": `"+hint+"`").WithCore()
	}
	text, err := Output(argv...)
	if err != nil {
		return New(component, Blocked, fmt.Sprintf("`%s` failed: %v", strings.Join(argv, " "), err), hint).WithCore()
	}
	if signedIn(text) {
		return New(component, Healthy, "signed in", "").WithCore()
	}
	return New(component, Blocked, "not signed in", hint).WithCore()
}

func claudeSignedIn(text string) bool {
	var value map[string]any
	if json.Unmarshal([]byte(text), &value) != nil {
		return false
	}
	return value["loggedIn"] == true
}

// ToolChecks covers the provider CLIs the project's roles use.
func ToolChecks(providers map[string]bool) []Check {
	var checks []Check
	if providers["codex"] {
		codex := Tool("tool.codex", "codex", true, []Requirement{
			{[]string{"codex", "queue", "--help"}, []string{"--thread", "--message"}},
			{[]string{"codex", "resume", "--help"}, []string{"SESSION_ID"}},
			{[]string{"codex", "--help"}, []string{"--add-dir", "--no-daemon"}},
		}, InstallCodex, "Trust in Orai's hooks is confirmed by Codex at launch (/hooks).")
		if codex.Status != Healthy && !strings.Contains(codex.Reason, "not on PATH") {
			codex.NextAction += "; `codex doctor` checks Codex's own install, login and config"
		}
		if v, _ := codex.Detail["version"].(string); codex.Status == Healthy && !AtLeast(v, CodexResumeRoots) {
			codex.Status, codex.Reason = Degraded, "Codex "+v+" may not restore a resumed session's workspace folders: a resumed role in a worktree may lose write access to the project folder"
			codex.NextAction = "Upgrade Codex to " + CodexResumeRoots + " or later"
		}
		checks = append(checks, codex)
		checks = append(checks, Account("account.codex", []string{"codex", "login", "status"},
			func(t string) bool { return strings.Contains(t, "Logged in") }, "codex login"))
	}
	if providers["claude"] {
		claude := Tool("tool.claude", "claude", true, []Requirement{
			{[]string{"claude", "--help"}, []string{"--session-id", "--resume", "--settings", "--mcp-config", "--name", "--effort", "--add-dir"}},
		}, InstallClaude, "Development channel consent is hidden from --help; Claude asks at launch.")
		if v, _ := claude.Detail["version"].(string); claude.Status == Healthy && !AtLeast(v, ClaudeTurnHooks) {
			claude.Status, claude.Reason = Degraded, "Claude Code "+v+" has no Interrupt hook: orai status cannot show cut turns, and the role warns of an unknown hook at launch"
			claude.NextAction = "Upgrade Claude Code to " + ClaudeTurnHooks + " or later (`claude update`)"
		}
		checks = append(checks, claude)
		checks = append(checks, Account("account.claude", []string{"claude", "auth", "status"}, claudeSignedIn, "claude auth login"))
	}
	return checks
}
