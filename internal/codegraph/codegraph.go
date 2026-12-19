// Package codegraph runs and diagnoses CodeGraph (colbymchenry/codegraph): setup and
// `orai code init` build each checkout's graph and rebuild one CodeGraph asks for;
// the diagnosis only reads. Orai never edits global config.
package codegraph

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// Component is the top-level check name; sub-checks are Component+".index" etc.
const Component = "codegraph"

// lookPath resolves a binary on PATH; tests swap it to simulate a missing "codegraph"
// without touching the real PATH.
var lookPath = exec.LookPath

// runJSON runs argv in cwd with a 60s timeout and decodes its stdout as JSON (an
// object for `status`, an array for `query`). A non-zero exit becomes an error built
// from stderr, falling back to stdout, then the bare exit code.
var runJSON = func(argv []string, cwd string) (any, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = cwd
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
			if exitErr, ok := err.(*exec.ExitError); ok {
				msg = fmt.Sprintf("exit %d", exitErr.ExitCode())
			} else {
				msg = err.Error()
			}
		}
		return nil, fmt.Errorf("%s", msg)
	}
	var value any
	if err := json.Unmarshal(stdout.Bytes(), &value); err != nil {
		return nil, err
	}
	return value, nil
}

func truthy(v any) bool {
	switch t := v.(type) {
	case nil:
		return false
	case bool:
		return t
	case string:
		return t != ""
	case float64:
		return t != 0
	case int:
		return t != 0
	default:
		return true
	}
}

func anyTruthy(m map[string]any) bool {
	for _, v := range m {
		if truthy(v) {
			return true
		}
	}
	return false
}

// quoted formats a value for a diagnostic detail string: single-quoted strings,
// "None" for a missing key, and the value's default formatting otherwise.
func quoted(v any) string {
	if v == nil {
		return "None"
	}
	if s, ok := v.(string); ok {
		return "'" + s + "'"
	}
	return fmt.Sprintf("%v", v)
}

// plain formats a value for a diagnostic detail string: "True"/"False" for booleans,
// "None" for a missing key, and the value's default formatting otherwise.
func plain(v any) string {
	switch t := v.(type) {
	case nil:
		return "None"
	case bool:
		if t {
			return "True"
		}
		return "False"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// Diagnose is the read-only CodeGraph diagnosis: not-configured → binary on PATH →
// `codegraph status` → index completeness/sync → (deep) a configured smoke symbol.
func Diagnose(p *project.Project, deep bool) []doctor.Check {
	cfg := p.Config.Codegraph
	if cfg == nil {
		return []doctor.Check{doctor.New(Component, doctor.NotConfigured, "no [integrations.codegraph] in orai.toml", "")}
	}
	binary, err := lookPath("codegraph")
	if err != nil {
		return []doctor.Check{doctor.New(Component, doctor.Blocked, "codegraph is not on PATH",
			doctor.InstallCodegraph)}
	}
	root := p.Root
	raw, err := runJSON([]string{binary, "status", "--json", root}, root)
	if err != nil {
		return []doctor.Check{doctor.New(Component, doctor.Blocked, fmt.Sprintf("codegraph status failed: %v", err),
			fmt.Sprintf(doctor.CannotRun, "codegraph"))}
	}
	status, _ := raw.(map[string]any)
	detail := map[string]any{
		"version":     status["version"],
		"lastIndexed": status["lastIndexed"],
		"fileCount":   status["fileCount"],
		"nodeCount":   status["nodeCount"],
	}
	if !truthy(status["initialized"]) {
		c := doctor.New(Component, doctor.NotReady, "the code graph has not been built for this project yet", "`orai code init`")
		return []doctor.Check{c.WithDetail(detail)}
	}
	index, _ := status["index"].(map[string]any)
	pending, _ := status["pendingChanges"].(map[string]any)
	state, _ := index["state"].(string)
	// `orai code init` (and setup) rebuild with the binary this check ran: with several
	// CodeGraph installs, a bare `codegraph` can resolve to an older one. The detail
	// names it; the step stays short.
	const rebuild = "`orai code init`"
	detail["binary"] = binary
	if state != "complete" {
		c := doctor.New(Component, doctor.Degraded,
			fmt.Sprintf("index state %s, reindex recommended=%s", quoted(index["state"]), plain(index["reindexRecommended"])),
			rebuild)
		return []doctor.Check{c.WithDetail(detail)}
	}
	if truthy(index["reindexRecommended"]) {
		detail["builtWithVersion"] = index["builtWithVersion"]
		c := doctor.New(Component, doctor.Degraded, "codegraph recommends a reindex: "+reindexReason(index, status), rebuild)
		return []doctor.Check{c.WithDetail(detail)}
	}

	var checks []doctor.Check
	var problems, steps []string
	if missing := unbuiltWorktrees(p); len(missing) > 0 {
		problems = append(problems, fmt.Sprintf("role worktree(s) without a code graph: %s (sessions there get no codegraph server, and searches from there read the project folder's graph)", strings.Join(missing, ", ")))
		steps = append(steps, "`orai code init`")
	}
	if stale := staleWorktrees(p, binary); len(stale) > 0 {
		var names []string
		for _, dir := range stale {
			names = append(names, relative(p, dir))
		}
		problems = append(problems, "role worktree(s) whose code graph CodeGraph asks to rebuild: "+strings.Join(names, ", "))
		if len(steps) == 0 {
			steps = append(steps, "`orai code init`")
		}
	}
	if len(problems) > 0 {
		c := doctor.New(Component+".worktrees", doctor.Degraded, strings.Join(problems, "; "), strings.Join(steps, ", then "))
		checks = append(checks, c.WithDetail(map[string]any{"binary": binary}))
	}
	if anyTruthy(pending) {
		c := doctor.New(Component+".index", doctor.Degraded,
			fmt.Sprintf("unsynced changes: added %v, modified %v, removed %v",
				orZero(pending["added"]), orZero(pending["modified"]), orZero(pending["removed"])), "`orai code sync`")
		checks = append(checks, c.WithDetail(detail))
	} else {
		c := doctor.New(Component+".index", doctor.Healthy, "index complete and in sync", "")
		checks = append(checks, c.WithDetail(detail))
	}

	if deep && cfg.SmokeSymbol != "" {
		rawRows, err := runJSON([]string{binary, "query", cfg.SmokeSymbol, "--json", "--limit", "5", "--path", root}, root)
		if err != nil {
			checks = append(checks, doctor.New(Component+".query", doctor.Blocked, fmt.Sprintf("symbol query failed: %v", err),
				"Run `codegraph query "+cfg.SmokeSymbol+"` in the project folder to see the error; `orai code init` rebuilds a graph CodeGraph reports as stale or incomplete"))
			return checks
		}
		rows, _ := rawRows.([]any)
		var found string
		for _, r := range rows {
			row, _ := r.(map[string]any)
			node, _ := row["node"].(map[string]any)
			if name, _ := node["name"].(string); name == cfg.SmokeSymbol {
				found, _ = node["filePath"].(string)
				break
			}
		}
		// An empty result is a lookup failure, never evidence that the symbol is absent.
		if found != "" {
			checks = append(checks, doctor.New(Component+".query", doctor.Healthy,
				fmt.Sprintf("%s found in %s", cfg.SmokeSymbol, found), ""))
		} else {
			checks = append(checks, doctor.New(Component+".query", doctor.Degraded,
				fmt.Sprintf("%s not returned; the index may be stale", cfg.SmokeSymbol), "`orai code sync`"))
		}
	}
	return checks
}

// SetupStep is `orai setup`'s codegraph step: build the graph once for the project
// folder and each role worktree that lacks one, then rebuild a graph CodeGraph asks
// for, skipping (never failing the whole setup) when the tool is not installed.
func SetupStep(p *project.Project) string {
	if p.Config.Codegraph == nil {
		return "codegraph: not configured"
	}
	binary, err := lookPath("codegraph")
	if err != nil {
		return "codegraph: skipped (CodeGraph is not installed; the tools step could not install it)"
	}
	var built, failed, rebuilt, rebuildFailed []string
	for _, dir := range Folders(p) {
		if !Indexed(dir) {
			if msg := buildQuiet(p, binary, dir); msg != "" {
				failed = append(failed, msg)
				continue
			}
			built = append(built, dir)
		}
		// After a build too: a graph copied from a neighbour carries its age.
		if !wantsRebuild(binary, dir) {
			continue
		}
		if msg := reindexFolder(binary, dir); msg != "" {
			rebuildFailed = append(rebuildFailed, folderName(p, dir)+": "+msg)
			continue
		}
		rebuilt = append(rebuilt, folderName(p, dir))
	}
	var parts []string
	switch {
	case len(failed) > 0:
		parts = append(parts, "init failed: "+strings.Join(failed, "; "))
	case len(built) == 1:
		parts = append(parts, "indexed")
	case len(built) > 1:
		parts = append(parts, fmt.Sprintf("indexed %d folders (the project folder and role worktrees)", len(built)))
	}
	if len(rebuilt) > 0 {
		parts = append(parts, "rebuilt "+strings.Join(rebuilt, ", ")+" (CodeGraph asked for it)")
	}
	if len(rebuildFailed) > 0 {
		parts = append(parts, "rebuild failed: "+strings.Join(rebuildFailed, "; "))
	}
	if len(parts) == 0 {
		return "codegraph: already indexed"
	}
	return "codegraph: " + strings.Join(parts, "; ")
}

// buildQuiet builds one missing graph: a copy of a neighbour's when there is one,
// else from scratch. It returns "" or the tail of the error output.
func buildQuiet(p *project.Project, binary, dir string) string {
	if SeedSource(p, dir) != "" {
		if _, err := build(p, binary, dir, io.Discard); err == nil {
			return ""
		}
	}
	return initFolder(binary, dir)
}

// wantsRebuild reports whether CodeGraph asks for dir's graph to be rebuilt: its
// status recommends a reindex or names an index state other than complete. A status
// that fails or carries neither value is not judged.
func wantsRebuild(binary, dir string) bool {
	raw, err := runJSON([]string{binary, "status", "--json", dir}, dir)
	if err != nil {
		return false
	}
	status, _ := raw.(map[string]any)
	if !truthy(status["initialized"]) {
		return false
	}
	index, _ := status["index"].(map[string]any)
	state, _ := index["state"].(string)
	return truthy(index["reindexRecommended"]) || (state != "" && state != "complete")
}

func folderName(p *project.Project, dir string) string {
	if dir == p.Root {
		return "the project folder"
	}
	return relative(p, dir)
}

// initFolder builds one folder's graph, returning "" or the tail of the error output.
var initFolder = func(binary, dir string) string { return runQuiet(binary, "init", dir) }

// reindexFolder rebuilds one folder's graph from scratch with the binary that judged
// it (`index` takes CodeGraph's write lock and waits for a running server to step
// aside), returning "" or the tail of the error output. --quiet keeps it from asking.
var reindexFolder = func(binary, dir string) string { return runQuiet(binary, "index", "--quiet", dir) }

// runQuiet runs binary with args for up to 600s, returning "" or the last 300
// characters of its error output.
func runQuiet(binary string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err == nil {
		return ""
	}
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
	return msg
}

func orZero(value any) any {
	if value == nil {
		return 0
	}
	return value
}

// reindexReason says why CodeGraph asks for a rebuild, from what its status names:
// frameworks found since the index was built, a newer extraction, or a newer version.
func reindexReason(index, status map[string]any) string {
	var reasons []string
	if changed, ok := index["frameworksChangedSinceIndex"].(map[string]any); ok {
		for _, kind := range []string{"added", "removed"} {
			if list, ok := changed[kind].([]any); ok && len(list) > 0 {
				var names []string
				for _, v := range list {
					names = append(names, plain(v))
				}
				reasons = append(reasons, "frameworks "+kind+" since the index was built ("+strings.Join(names, ", ")+")")
			}
		}
	}
	built, current := plain(index["builtWithExtractionVersion"]), plain(index["currentExtractionVersion"])
	if built != current && index["currentExtractionVersion"] != nil {
		reasons = append(reasons, "the index was extracted with version "+built+", this codegraph extracts with "+current)
	}
	if v, now := plain(index["builtWithVersion"]), plain(status["version"]); index["builtWithVersion"] != nil && v != now {
		reasons = append(reasons, "the index was built by codegraph "+v+"; the one run now is "+now)
	}
	if len(reasons) == 0 {
		return "its status gives no reason"
	}
	return strings.Join(reasons, "; ")
}

// staleWorktrees lists the built role worktrees whose `codegraph status --json` says
// reindexRecommended (CodeGraph asks for a rebuild after some upgrades). A folder whose
// status fails or carries no such value is not judged.
func staleWorktrees(p *project.Project, binary string) []string {
	var stale []string
	for _, dir := range Folders(p)[1:] {
		if !Indexed(dir) {
			continue
		}
		raw, err := runJSON([]string{binary, "status", "--json", dir}, dir)
		if err != nil {
			continue
		}
		status, _ := raw.(map[string]any)
		index, _ := status["index"].(map[string]any)
		if truthy(index["reindexRecommended"]) {
			stale = append(stale, dir)
		}
	}
	return stale
}

func relative(p *project.Project, dir string) string {
	rel, err := filepath.Rel(p.Root, dir)
	if err != nil {
		return dir
	}
	return filepath.ToSlash(rel)
}

// unbuiltWorktrees lists the role worktrees (beyond the project folder) that exist but
// have no code graph.
func unbuiltWorktrees(p *project.Project) []string {
	var missing []string
	for _, dir := range Folders(p)[1:] {
		if !Indexed(dir) {
			missing = append(missing, relative(p, dir))
		}
	}
	return missing
}
