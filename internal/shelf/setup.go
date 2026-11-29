package shelf

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/project"
)

// lifecycleCall is the seam SetupStep calls Lifecycle through; tests replace it so
// `orai setup` never runs a real qmd during a test.
var lifecycleCall = Lifecycle

// SetupStep is `orai setup`'s shelf step: bring the project shelf up once Markdown
// documents exist, skipping (never failing the whole setup) when the engine is not
// installed or there is nothing to index yet.
func SetupStep(p *project.Project, out io.Writer) string {
	if p.Config.Shelf == nil {
		return "shelf: not configured"
	}
	if !UsesQMD(p) {
		return "shelf: " + BuiltIn + " (nothing to install, start or sync)"
	}
	if _, err := lookPath("qmd"); err != nil {
		return "shelf: skipped (the shelf engine QMD is not installed; `orai shelf --help` shows how to add it)"
	}
	s := NewSettings(p)
	found := false
	for _, name := range s.collectionNames() {
		folder := s.Collections[name]
		if info, err := os.Stat(folder); err == nil && info.IsDir() && hasMarkdown(folder) {
			found = true
			break
		}
	}
	if !found {
		return "shelf: skipped (no Markdown documents in " + strings.Join(s.collectionNames(), ", ") + " yet; add some, then `orai shelf init`)"
	}
	action := "init"
	if exists(s.ConfigFile) && exists(s.DB) {
		action = "recover"
	}
	// Setup shows one line per step: the lifecycle's own progress and check lines stay
	// out of it, and a failure carries the failed checks and the next step.
	if action == "init" {
		fmt.Fprintln(out, "  · shelf: building the QMD index (the first run downloads the embedding model, about 0.6 GB)")
	}
	if err := lifecycleCall(p, action, io.Discard); err != nil {
		return fmt.Sprintf("shelf: %s failed: %v", action, err)
	}
	return fmt.Sprintf("shelf: ready (%s) at %s", action, s.Endpoint)
}

// hasMarkdown reports whether folder contains a *.md file at any depth. Matches
// pathlib's rglob("*.md"), which is case-sensitive on every platform Orai supports.
func hasMarkdown(folder string) bool {
	found := false
	_ = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// MCPServers returns the per-process MCP entries injected at role launch for provider
// (codex or claude); empty unless the shelf runs on QMD. Global CLI config is left
// alone; CodeGraph registration stays the user's own choice
// (`codegraph install --location local`) and is never injected here.
func MCPServers(p *project.Project, provider string) map[string]map[string]any {
	servers := map[string]map[string]any{}
	if !UsesQMD(p) {
		return servers
	}
	s := NewSettings(p)
	if provider == "codex" {
		servers[s.ServerName] = map[string]any{
			"url":                 s.Endpoint,
			"startup_timeout_sec": 20,
			"tool_timeout_sec":    180,
		}
	} else {
		servers[s.ServerName] = map[string]any{"type": "http", "url": s.Endpoint}
	}
	return servers
}
