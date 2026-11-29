package openspec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
)

// 시나리오: OpenSpec 폴더가 있는데 선언이 없다
func TestUndeclaredOpenSpecFolderIsPointedOut(t *testing.T) {
	root := t.TempDir()
	p := &project.Project{Root: root, Config: &config.Config{}}
	if got := SetupStep(p); got != "openspec: not configured" {
		t.Fatalf("without a folder: %q", got)
	}
	if c := Diagnose(p, false); c[0].NextAction != "" {
		t.Fatalf("without a folder: %+v", c[0])
	}
	if err := os.MkdirAll(filepath.Join(root, "openspec", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := SetupStep(p); !strings.Contains(got, "[integrations.openspec]") {
		t.Fatalf("with a folder: %q", got)
	}
	if c := Diagnose(p, false); !strings.Contains(c[0].NextAction, "[integrations.openspec]") {
		t.Fatalf("with a folder: %+v", c[0])
	}
}
