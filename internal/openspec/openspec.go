// Package openspec connects OpenSpec (Fission-AI/OpenSpec), the project's spec layer.
// OpenSpec owns the spec format, its CLI and the skills for its steps. Orai declares it
// in orai.toml, runs `openspec init` with OpenSpec's skills installed for every project
// on this computer (global scope), keeps OpenSpec's telemetry off in role sessions
// unless the project turns it on, and diagnoses its state. Orai never edits OpenSpec's
// skills itself.
package openspec

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// Component is the top-level check name; the spec validation is Component+".specs".
const Component = "openspec"

const (
	// Changes is the folder whose presence says `openspec init` ran here: setup itself
	// creates openspec/config.yaml and openspec/specs before init, but not this one.
	Changes = config.OpenSpecDir + "/changes"
	// MinMajor is the first OpenSpec release whose CLI the skill's workflow was written
	// for (1.x wrote commands and an AGENTS.md block on init).
	MinMajor = 2
)

// InitArgs is `openspec init` with OpenSpec's skills for Claude Code and Codex in the
// user's folders (~/.claude/skills, ~/.agents/skills): one copy for every project,
// refreshed by `openspec update` after OpenSpec is upgraded. Nothing goes into the
// project's skill folders. Run again in a project that is set up, it adds the skills and
// keeps the project's files, except in a project that keeps its own OpenSpec skills: there
// it deletes them, edited or not, and clears skillsScope. Never run it in one (keepsSkills).
var InitArgs = []string{"init", "--tools", "claude,codex", "--scope", "global", "--no-animation", "--no-copilot-cloud"}

// FoldersArgs is `openspec init` for a project that keeps its own skills: it makes the
// openspec folders and touches no skill. (`--scope project` would write over edited ones.)
var FoldersArgs = []string{"init", "--tools", "none", "--no-animation", "--no-copilot-cloud"}

// projectSkillsHint is the command that puts OpenSpec's skills in the project. Orai only
// names it: what goes into the repository is the project's choice.
const projectSkillsHint = "`openspec init --tools claude,codex --scope project`"

// SkillDirs are where InitArgs puts OpenSpec's entry skill, relative to the home folder.
var SkillDirs = []string{".claude/skills/openspec", ".agents/skills/openspec"}

// home is the user's home folder; tests swap it.
var home = os.UserHomeDir

// missingSkills lists the SkillDirs that are not there ("" for none).
func missingSkills() []string {
	h, err := home()
	if err != nil || h == "" {
		return nil
	}
	var missing []string
	for _, rel := range SkillDirs {
		if _, err := os.Stat(filepath.Join(h, filepath.FromSlash(rel))); err != nil {
			missing = append(missing, "~/"+rel)
		}
	}
	return missing
}

// readConfig is the project's OpenSpec config, nil when there is none. Orai looks for
// single top-level lines in it and parses no YAML.
func readConfig(root string) []byte {
	for _, name := range []string{"config.yaml", "config.yml"} {
		if data, err := os.ReadFile(filepath.Join(root, config.OpenSpecDir, name)); err == nil {
			return data
		}
	}
	return nil
}

// hasSkills reports an OpenSpec skill in the project's <folder>/skills. A name is enough:
// OpenSpec links the ones in .claude to .agents.
func hasSkills(root, folder string) bool {
	entries, _ := os.ReadDir(filepath.Join(root, folder, "skills"))
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasPrefix(e.Name(), "openspec") })
}

// roleSkills reports OpenSpec skills in the project that Claude Code or Codex reads.
func roleSkills(root string) bool { return hasSkills(root, ".claude") || hasSkills(root, ".agents") }

var projectScope = regexp.MustCompile(`(?m)^skillsScope\s*:\s*["']?project["']?\s*(#.*)?$`)

// keepsSkills reports a project that keeps OpenSpec's skills in the repository: some
// tool's are there (a global init deletes every tool's), or its config says so.
func keepsSkills(root string) bool {
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") && hasSkills(root, e.Name()) {
			return true
		}
	}
	return projectScope.Match(readConfig(root))
}

// lookPath resolves a binary on PATH; tests swap it.
var lookPath = exec.LookPath

// run runs argv in dir with env added to this process's environment and returns stdout.
// A non-zero exit becomes an error built from stderr, falling back to stdout, and is
// returned with the stdout it printed.
var run = func(argv []string, dir string, env []string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("timed out")
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg == "" {
			msg = err.Error()
		}
		if len(msg) > 300 {
			msg = msg[len(msg)-300:]
		}
		return stdout.Bytes(), fmt.Errorf("%s", msg)
	}
	return stdout.Bytes(), nil
}

// Env is what a process running OpenSpec for this project gets: telemetry off unless
// the project turned it on. Nil when OpenSpec is not declared or telemetry is on.
func Env(cfg *config.OpenSpec) []string {
	if cfg == nil || cfg.Telemetry {
		return nil
	}
	return []string{"OPENSPEC_TELEMETRY=0"}
}

var versionPattern = regexp.MustCompile(`(\d+)\.\d+\.\d+`)

// version runs `openspec --version` and returns the version and its major number.
func version(binary, root string, env []string) (string, int, error) {
	out, err := run([]string{binary, "--version"}, root, env, 30*time.Second)
	if err != nil {
		return "", 0, err
	}
	m := versionPattern.FindStringSubmatch(string(out))
	if m == nil {
		return strings.TrimSpace(string(out)), 0, fmt.Errorf("unrecognized version output %q", strings.TrimSpace(string(out)))
	}
	major, _ := strconv.Atoi(m[1])
	return m[0], major, nil
}

func initialized(root string) bool {
	info, err := os.Stat(filepath.Join(root, filepath.FromSlash(Changes)))
	return err == nil && info.IsDir()
}

// Diagnose is the read-only OpenSpec diagnosis: not-configured → binary on PATH →
// version → initialized → skills → (deep) the main specs validate → schema.
func Diagnose(p *project.Project, deep bool) []doctor.Check {
	cfg := p.Config.OpenSpec
	if cfg == nil {
		next := ""
		if undeclared(p.Root) {
			next = undeclaredHint
		}
		return []doctor.Check{doctor.New(Component, doctor.NotConfigured, "no [integrations.openspec] in orai.toml", next)}
	}
	binary, err := lookPath("openspec")
	if err != nil {
		return []doctor.Check{doctor.New(Component, doctor.Blocked, "openspec is not on PATH", doctor.InstallOpenSpec)}
	}
	env := Env(cfg)
	ver, major, err := version(binary, p.Root, env)
	if err != nil {
		return []doctor.Check{doctor.New(Component, doctor.Blocked, fmt.Sprintf("openspec --version failed: %v", err),
			fmt.Sprintf(doctor.CannotRun, "openspec"))}
	}
	detail := map[string]any{"version": ver, "telemetry": cfg.Telemetry}
	if major < MinMajor {
		c := doctor.New(Component, doctor.Unsupported,
			fmt.Sprintf("OpenSpec %s is too old (needs %d.0 or later)", ver, MinMajor), doctor.InstallOpenSpec)
		return []doctor.Check{c.WithDetail(detail)}
	}
	if !initialized(p.Root) {
		c := doctor.New(Component, doctor.NotReady,
			"OpenSpec is not set up in this project yet (no "+Changes+")", "`orai setup`")
		return []doctor.Check{c.WithDetail(detail)}
	}
	schema := schemaChecks(binary, p.Root, env, deep)
	where := "its skills installed for every project"
	if roleSkills(p.Root) {
		where = "its skills kept in this project"
	} else if missing := missingSkills(); len(missing) > 0 && keepsSkills(p.Root) {
		c := doctor.New(Component, doctor.Degraded,
			fmt.Sprintf("OpenSpec %s is set up here and its skills belong in this project, but Claude Code and Codex have none", ver),
			projectSkillsHint+", then commit them")
		return append([]doctor.Check{c.WithDetail(detail)}, schema...)
	} else if len(missing) > 0 {
		c := doctor.New(Component, doctor.Degraded,
			fmt.Sprintf("OpenSpec %s is set up here, but its skills are not installed for this computer (%s)", ver, strings.Join(missing, ", ")),
			"`orai setup` (runs `openspec init --tools claude,codex --scope global`)")
		return append([]doctor.Check{c.WithDetail(detail)}, schema...)
	}
	checks := []doctor.Check{doctor.New(Component, doctor.Healthy,
		fmt.Sprintf("OpenSpec %s, %s", ver, where), "").WithDetail(detail)}

	return append(append(checks, specsCheck(binary, p.Root, env, deep)), schema...)
}

// specsCheck validates the main specs when deep.
func specsCheck(binary, root string, env []string, deep bool) doctor.Check {
	if !deep {
		return doctor.New(Component+".specs", doctor.NotChecked, "spec validation runs with --deep", "")
	}
	out, runErr := run([]string{binary, "validate", "--specs", "--json", "--no-interactive"}, root, env, 120*time.Second)
	// validate exits 1 when a spec is invalid and still prints the report: read that
	// first. A failed run that names no invalid spec is never healthy.
	failedRun := func() doctor.Check {
		return doctor.New(Component+".specs", doctor.Blocked, fmt.Sprintf("openspec validate failed: %v", runErr),
			"Run `openspec validate --specs` in the project folder to see the error")
	}
	var report struct {
		Items []struct {
			ID    string `json:"id"`
			Valid bool   `json:"valid"`
		} `json:"items"`
	}
	if err := json.Unmarshal(out, &report); err != nil {
		if runErr != nil {
			return failedRun()
		}
		return doctor.New(Component+".specs", doctor.Blocked,
			fmt.Sprintf("openspec validate printed something other than its JSON report: %v", err),
			"Run `openspec validate --specs --json` in the project folder to see the output")
	}
	var failed []string
	for _, item := range report.Items {
		if !item.Valid {
			failed = append(failed, item.ID)
		}
	}
	if len(failed) > 0 {
		return doctor.New(Component+".specs", doctor.Degraded,
			fmt.Sprintf("%d of %d spec(s) fail validation: %s", len(failed), len(report.Items), strings.Join(failed, ", ")),
			"`openspec validate --specs` shows what each one lacks")
	}
	if runErr != nil {
		return failedRun()
	}
	return doctor.New(Component+".specs", doctor.Healthy, fmt.Sprintf("%d spec(s) valid", len(report.Items)), "")
}

// SetupStep is `orai setup`'s OpenSpec step: `openspec init` with the global skills when
// the project is not set up or this computer lacks the skills, skipping (never failing
// the whole setup) when the tool is missing or too old. A project that keeps its own
// skills gets only the openspec folders, when they are missing.
// OpenSpec keeps an existing openspec/config.yaml, so the starter rules setup wrote
// before this step stay.
func SetupStep(p *project.Project) string {
	cfg := p.Config.OpenSpec
	if cfg == nil {
		if undeclared(p.Root) {
			return "openspec: not configured (" + undeclaredHint + ")"
		}
		return "openspec: not configured"
	}
	binary, err := lookPath("openspec")
	if err != nil {
		return "openspec: skipped (OpenSpec is not installed; the tools step could not install it)"
	}
	ready, own := initialized(p.Root), keepsSkills(p.Root)
	args, kept := InitArgs, ""
	if own {
		args = FoldersArgs
		if roleSkills(p.Root) {
			kept = " (its skills are kept in this project)"
		} else if len(missingSkills()) > 0 {
			kept = "; its skills belong in this project but Claude Code and Codex have none: " + projectSkillsHint
		}
	}
	if ready && (own || len(missingSkills()) == 0) {
		return "openspec: already set up" + kept
	}
	env := Env(cfg)
	ver, major, err := version(binary, p.Root, env)
	if err != nil {
		return "openspec: init failed: openspec --version: " + err.Error()
	}
	if major < MinMajor {
		return fmt.Sprintf("openspec: skipped (OpenSpec %s is too old; `mise use -g %s`, then `orai setup`)", ver, doctor.SpecOpenSpec)
	}
	if _, err := run(append([]string{binary}, args...), p.Root, env, 120*time.Second); err != nil {
		return "openspec: init failed: " + err.Error()
	}
	if own {
		return "openspec: set up (specs in " + config.OpenSpecSpecs + ")" + kept
	}
	if ready {
		return "openspec: installed its skills for every project on this computer (~/.claude/skills, ~/.agents/skills)"
	}
	return "openspec: set up (specs in " + config.OpenSpecSpecs + ", its skills in ~/.claude/skills and ~/.agents/skills)"
}

// undeclaredHint is said when a project keeps OpenSpec files but does not declare it:
// setup never edits an existing orai.toml, so the table has to be added by hand.
const undeclaredHint = "openspec/ is here: add `[integrations.openspec]` to orai.toml for spec checks and quiet role sessions"

func undeclared(root string) bool {
	info, err := os.Stat(filepath.Join(root, config.OpenSpecDir))
	return err == nil && info.IsDir()
}

// Change is an active (not archived) change in one checkout and how many of its tasks
// are checked there. Complete is OpenSpec's judgment that all of them are.
type Change struct {
	Name      string `json:"name"`
	Completed int    `json:"completed"`
	Total     int    `json:"total"`
	Complete  bool   `json:"complete,omitempty"`
}

// progressTimeout bounds one `openspec list --json`, so a slow checkout cannot hold up
// `orai board`.
var progressTimeout = 5 * time.Second

// Progress lists the active changes in dir, as `openspec list --json` run there
// judges them (OpenSpec owns the task format; Orai parses no YAML or tasks.md). ok is
// false when there is nothing to report: OpenSpec is not declared or dir has no
// openspec folder. A failure is an error, never an empty list.
func Progress(cfg *config.OpenSpec, dir string) (changes []Change, ok bool, err error) {
	if cfg == nil {
		return nil, false, nil
	}
	if info, statErr := os.Stat(filepath.Join(dir, config.OpenSpecDir)); statErr != nil || !info.IsDir() {
		return nil, false, nil
	}
	binary, err := lookPath("openspec")
	if err != nil {
		return nil, true, fmt.Errorf("openspec is not on PATH")
	}
	out, err := run([]string{binary, "list", "--json"}, dir, Env(cfg), progressTimeout)
	if err != nil {
		return nil, true, err
	}
	var listed struct {
		Changes []struct {
			Name      string `json:"name"`
			Completed int    `json:"completedTasks"`
			Total     int    `json:"totalTasks"`
			Status    string `json:"status"`
		} `json:"changes"`
	}
	if err := json.Unmarshal(out, &listed); err != nil {
		return nil, true, fmt.Errorf("unreadable openspec list output: %v", err)
	}
	changes = []Change{}
	for _, c := range listed.Changes {
		changes = append(changes, Change{Name: c.Name, Completed: c.Completed, Total: c.Total, Complete: c.Status == "complete"})
	}
	return changes, true, nil
}
