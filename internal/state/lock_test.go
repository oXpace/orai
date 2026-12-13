package state

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// 시나리오: 끝난 실행의 잠금을 다른 프로세스가 쥐고 있다 (#141)
func TestAStaleRoleLockIsReplaced(t *testing.T) {
	f := RoleFiles{Dir: filepath.Join(t.TempDir(), "roles"), Role: "pm"}
	leaked, err := RoleLock(f) // stands for a daemon that inherited the lock
	if err != nil {
		t.Fatal(err)
	}
	defer leaked.Close()

	if err := WriteJSON(f.State(), map[string]any{"status": "running", "owner_pid": float64(4242)}); err != nil {
		t.Fatal(err)
	}
	if _, err := RoleLock(f); !errors.Is(err, ErrRunning) || !strings.Contains(err.Error(), "orai pid 4242") {
		t.Fatalf("a running role: %v", err)
	}
	if !Locked(f) {
		t.Fatal("a running role is not locked")
	}

	if err := WriteJSON(f.State(), map[string]any{"status": "stopped"}); err != nil {
		t.Fatal(err)
	}
	if Locked(f) {
		t.Fatal("an ended run still reads as running")
	}
	next, err := RoleLock(f)
	if err != nil {
		t.Fatalf("the stale lock blocked a new run: %v", err)
	}
	defer next.Close()
	if err := WriteJSON(f.State(), map[string]any{"status": "running"}); err != nil {
		t.Fatal(err)
	}
	if _, err := RoleLock(f); !errors.Is(err, ErrRunning) {
		t.Fatalf("the new run is not exclusive: %v", err)
	}
}
