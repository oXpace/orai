// Package tools installs the external tools a project's integrations need with mise
// (install-tools-with-mise) and diagnoses which copy PATH finds.
//
// Tools go into the user's global mise config (`mise use -g`, no version: it follows
// the latest): their data (openspec/, .codegraph/, the QMD index) is per project
// anyway. A tool already on PATH, from any source, is left alone. Codex and Claude Code
// are the user's to install. `npm install -g` is never used: it installs inside the
// active Node version, so changing Node loses the tool, and a copy left there hides
// mise's.
package tools

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/shelf"
)

// Tool is one tool Orai can install: the binary, its mise spec, a spec to try when the
// first one fails, and its npm package (to name an `npm -g` copy).
type Tool struct {
	Binary, Spec, Fallback, NPM string
}

var (
	OpenSpec  = Tool{"openspec", doctor.SpecOpenSpec, "npm:@fission-ai/openspec", "@fission-ai/openspec"}
	CodeGraph = Tool{"codegraph", doctor.SpecCodegraph, "", "@colbymchenry/codegraph"}
	QMD       = Tool{"qmd", doctor.SpecQMD, "", "@tobilu/qmd"}
)

// Installs reports whether spec, a name in a mise config, is one this tool is known to be
// installed by: its binary name, its specs or its npm package, options ([node=24]) aside.
func (t Tool) Installs(spec string) bool {
	plain := func(s string) string {
		s, _, _ = strings.Cut(s, "[")
		return s
	}
	for _, known := range []string{t.Binary, t.Spec, t.Fallback, "npm:" + t.NPM} {
		if known != "" && strings.EqualFold(plain(spec), plain(known)) {
			return true
		}
	}
	return false
}

// Wanted lists the tools the project's integrations need.
func Wanted(p *project.Project) []Tool {
	cfg := p.Config
	var out []Tool
	if cfg.OpenSpec != nil {
		out = append(out, OpenSpec)
	}
	if cfg.Codegraph != nil {
		out = append(out, CodeGraph)
	}
	if shelf.UsesQMD(p) {
		out = append(out, QMD)
	}
	return out
}

// LookPath finds a binary; tests replace it.
var LookPath = exec.LookPath

// Mise runs mise with args and returns its combined output; tests replace it. MISE_YES
// is dropped so nothing is trusted on the user's behalf.
var Mise = func(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "mise", args...)
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "MISE_YES=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

// Shims is mise's shims folder, put first on this process's PATH after an install so
// the later setup steps find the new tool; tests replace it.
var Shims = func() string {
	if dir := os.Getenv("MISE_DATA_DIR"); dir != "" {
		return filepath.Join(dir, "shims")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "mise", "shims")
}

// SetupStep is setup's tools step: install each wanted tool that PATH lacks with
// `mise use -g`. It runs in both setup modes; the global mise config is the user's
// folder, so the step names what it added.
func SetupStep(p *project.Project) string {
	var missing []Tool
	for _, t := range Wanted(p) {
		if _, err := LookPath(t.Binary); err != nil {
			missing = append(missing, t)
		}
	}
	if len(missing) == 0 {
		return "tools: present"
	}
	if _, err := LookPath("mise"); err != nil {
		var names []string
		for _, t := range missing {
			names = append(names, t.Binary)
		}
		return "tools: skipped (" + strings.Join(names, ", ") + " missing and mise is not installed: https://mise.jdx.dev)"
	}
	var added, failed []string
	for _, t := range missing {
		used := t.Spec
		out, err := Mise(p.Root, "use", "-g", t.Spec)
		if err != nil && t.Fallback != "" {
			used = t.Fallback
			out, err = Mise(p.Root, "use", "-g", t.Fallback)
		}
		if err != nil {
			failed = append(failed, t.Binary+" ("+lastLine(out)+")")
			continue
		}
		added = append(added, t.Binary+" ("+used+")")
	}
	if len(added) > 0 {
		if shims := Shims(); shims != "" {
			os.Setenv("PATH", shims+string(os.PathListSeparator)+os.Getenv("PATH"))
		}
	}
	var parts []string
	if len(added) > 0 {
		parts = append(parts, "added to the global mise config: "+strings.Join(added, ", ")+" (undo: mise unuse -g <spec>)")
	}
	if len(failed) > 0 {
		parts = append(parts, "failed: "+strings.Join(failed, ", "))
	}
	return "tools: " + strings.Join(parts, "; ")
}

func lastLine(text string) string {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// nodeCopy matches a binary that `npm install -g` put inside one Node version
// (mise's node install, nvm, fnm, volta).
var nodeCopy = regexp.MustCompile(`/(installs/node|\.nvm/versions/node|fnm/node-versions|\.volta/tools/image/node)/([^/]+)/`)

// PathCheck is doctor's install.path: for orai and each wanted tool, whether PATH finds
// a copy inside one Node version (`npm -g`) or another copy before mise's.
func PathCheck(p *project.Project) doctor.Check {
	const component = "install.path"
	tools := append([]Tool{{Binary: "orai"}}, Wanted(p)...)
	_, miseErr := LookPath("mise")
	var problems, steps []string
	for _, t := range tools {
		path, err := LookPath(t.Binary)
		if err != nil {
			continue // the tool's own check says it is missing
		}
		if m := nodeCopy.FindStringSubmatch(path); m != nil && t.NPM != "" {
			bin := path[:strings.Index(path, m[0])+len(m[0])] + "bin"
			problems = append(problems, t.Binary+" on PATH is an `npm -g` copy inside Node "+m[2]+" ("+path+"): it goes when Node changes and hides a mise install")
			steps = append(steps, "`"+filepath.Join(bin, "npm")+" rm -g "+t.NPM+"`, then `orai setup`")
			continue
		}
		if miseErr != nil {
			continue
		}
		which, err := Mise(p.Root, "which", t.Binary)
		if err != nil || which == "" {
			continue
		}
		if !samePath(path, which) && !strings.HasPrefix(path, Shims()+string(filepath.Separator)) {
			problems = append(problems, "PATH finds "+t.Binary+" at "+path+" before mise's "+which)
			steps = append(steps, "remove "+path+" or put mise first on PATH (`mise activate`)")
		}
	}
	if len(problems) == 0 {
		return doctor.New(component, doctor.Healthy, "PATH finds the tools mise installed", "")
	}
	return doctor.New(component, doctor.Degraded, strings.Join(problems, "; "), strings.Join(steps, "; "))
}

func samePath(a, b string) bool {
	ra, _ := filepath.EvalSymlinks(a)
	rb, _ := filepath.EvalSymlinks(b)
	return a == b || (ra != "" && ra == rb)
}
