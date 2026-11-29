package setup

import (
	"bytes"
	"testing"
)

// 시나리오: setup은 단계마다 표시 하나와 한 줄을 낸다
func TestStepLinesCarryAMarkAndStayPlainOutsideATerminal(t *testing.T) {
	var out bytes.Buffer
	for _, line := range []string{"openspec: set up (x)", "openspec: not configured", "shelf: init failed: boom", "codegraph: skipped (y)"} {
		stepLine(&out, line)
	}
	want := "  ✓ openspec: set up (x)\n  - openspec: not configured\n  ✗ shelf: init failed: boom\n  - codegraph: skipped (y)\n"
	if out.String() != want {
		t.Fatalf("got\n%q\nwant\n%q", out.String(), want)
	}
}
