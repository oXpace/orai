package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// 시나리오: 올릴 때 할 일
func TestNotesShowOnlyWhatCameAfterTheLastSetup(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, project.ConfigName), []byte("schema = 2\nsession = \"t\"\n"), 0o644)
	p, _ := project.Load(root)
	saved := version.Version
	t.Cleanup(func() { version.Version = saved })
	version.Version = "0.13.0"
	state.WriteJSON(filepath.Join(p.StateDir(), "project.json"), map[string]any{"initialized_by": "0.12.0"})
	notes := pendingNotes(p)
	if len(notes) != 3 || !strings.HasPrefix(notes[0], "since 0.12.0: ") {
		t.Fatalf("notes %v", notes)
	}
	if notes := pendingNotes(p); len(notes) != 0 {
		t.Fatalf("second setup: %v", notes)
	}
	version.Version = "dev"
	if notes := pendingNotes(p); notes != nil {
		t.Fatalf("dev: %v", notes)
	}
}
