package providers

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/oXpace/orai/internal/state"
)

// LedgerLimit is the size at which the notified ledger is rotated to its one older copy
// (AMQ keeps notification-attempts.jsonl the same way).
var LedgerLimit int64 = 256 * 1024

// Notified is one line of a role's notified ledger: an ID a notifier announced, when,
// and which notifier (provider, process, run nonce) did.
type Notified struct {
	ID       string `json:"id"`
	At       string `json:"at"`
	Provider string `json:"provider"`
	PID      int    `json:"pid"`
	Nonce    string `json:"nonce"`
	// ReRing marks an ID announced once more because it stayed unreceived.
	ReRing bool `json:"re_ring,omitempty"`
}

// Ledger appends what a notifier just announced to the role's notified ledger. It is
// written after the announcement and never fails it: the ledger is evidence for `orai
// trace`, not part of delivery.
func Ledger(files state.RoleFiles, provider, nonce string, ids []string, now time.Time) {
	ledger(files, provider, nonce, ids, now, false)
}

// LedgerReRing is Ledger for IDs announced once more (re_ring: true).
func LedgerReRing(files state.RoleFiles, provider, nonce string, ids []string, now time.Time) {
	ledger(files, provider, nonce, ids, now, true)
}

func ledger(files state.RoleFiles, provider, nonce string, ids []string, now time.Time, again bool) {
	if len(ids) == 0 {
		return
	}
	path := files.Notified()
	if info, err := os.Stat(path); err == nil && info.Size() >= LedgerLimit {
		_ = os.Rename(path, path+".1")
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer file.Close()
	at := now.UTC().Format(time.RFC3339)
	var lines []byte
	for _, id := range ids {
		line, _ := json.Marshal(Notified{ID: id, At: at, Provider: provider, PID: os.Getpid(), Nonce: nonce, ReRing: again})
		lines = append(append(lines, line...), '\n')
	}
	_, _ = file.Write(lines) // one write, so lines from one announcement stay together
}

// LedgerState is what a role's ledger shows about one ID (AMQ trace's states).
const (
	LedgerAbsent   = "ledger_absent"            // no ledger file, current or rotated
	LedgerNoRecord = "ledger_present_no_record" // a ledger exists without this ID
	LedgerRecord   = "record_present"
)

// ReadLedger returns every record of id in the role's ledger, older copy first, and the
// ledger state. A torn or foreign line is skipped; an unreadable file is an error.
func ReadLedger(files state.RoleFiles, id string) ([]Notified, string, error) {
	var records []Notified
	present := false
	for _, path := range []string{files.Notified() + ".1", files.Notified()} {
		file, err := os.Open(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, "", err
		}
		present = true
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 1<<20)
		for scanner.Scan() {
			var record Notified
			if json.Unmarshal(scanner.Bytes(), &record) == nil && record.ID == id {
				records = append(records, record)
			}
		}
		err = scanner.Err()
		file.Close()
		if err != nil {
			return nil, "", err
		}
	}
	switch {
	case len(records) > 0:
		return records, LedgerRecord, nil
	case present:
		return nil, LedgerNoRecord, nil
	}
	return nil, LedgerAbsent, nil
}
