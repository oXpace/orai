package providers

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/oXpace/orai/internal/state"
)

func TestLedgerRecordsAndRotates(t *testing.T) {
	files := state.RoleFiles{Dir: t.TempDir(), Role: "dev"}
	if _, ledger, err := ReadLedger(files, "a"); err != nil || ledger != LedgerAbsent {
		t.Fatalf("absent: %s %v", ledger, err)
	}
	Ledger(files, "claude", "run-1", nil, time.Now()) // nothing announced: no file
	if _, err := os.Stat(files.Notified()); !os.IsNotExist(err) {
		t.Fatalf("empty announcement wrote a ledger: %v", err)
	}
	Ledger(files, "claude", "run-1", []string{"a", "b"}, time.Now())
	if _, ledger, _ := ReadLedger(files, "c"); ledger != LedgerNoRecord {
		t.Fatalf("no record: %s", ledger)
	}
	// A torn last line (a write cut short) is skipped, not fatal.
	f, _ := os.OpenFile(files.Notified(), os.O_WRONLY|os.O_APPEND, 0o600)
	f.WriteString(`{"id":"a","at":"2026`)
	f.Close()
	// A new run announces the same ID again under its own nonce: both records show.
	old := LedgerLimit
	LedgerLimit = 1
	t.Cleanup(func() { LedgerLimit = old })
	Ledger(files, "codex", "run-2", []string{"a"}, time.Now())
	records, ledger, err := ReadLedger(files, "a")
	if err != nil || ledger != LedgerRecord || len(records) != 2 {
		t.Fatalf("records %+v %s %v", records, ledger, err)
	}
	if records[0].Nonce != "run-1" || records[0].Provider != "claude" || records[1].Nonce != "run-2" ||
		records[1].PID != os.Getpid() || !strings.HasSuffix(records[1].At, "Z") {
		t.Fatalf("records %+v", records)
	}
	if _, err := os.Stat(files.Notified() + ".1"); err != nil {
		t.Fatalf("rotated copy: %v", err)
	}
	// Only one rotated copy is kept.
	Ledger(files, "codex", "run-3", []string{"x"}, time.Now())
	if records, _, _ := ReadLedger(files, "a"); len(records) != 1 || records[0].Nonce != "run-2" {
		t.Fatalf("after second rotation %+v", records)
	}
}
