// Package state holds private local state: atomic JSON, per-role locks and
// superseded-session history. Directories are 0700 and files 0600.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

// PrivateDirs creates every missing directory as 0700. os.MkdirAll would apply the
// mode only after umask, and callers rely on the exact permissions.
func PrivateDirs(dir string) error {
	var missing []string
	for current := dir; ; current = filepath.Dir(current) {
		if _, err := os.Lstat(current); err == nil {
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		missing = append(missing, current)
		if filepath.Dir(current) == current {
			break
		}
	}
	for i := len(missing) - 1; i >= 0; i-- {
		if err := os.Mkdir(missing[i], 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
		if err := os.Chmod(missing[i], 0o700); err != nil {
			return err
		}
	}
	return nil
}

// AtomicWrite writes data to a temporary file in the same directory, syncs it and
// renames it over path, so readers see either the old or the new content.
func AtomicWrite(path string, data []byte, mode os.FileMode) error {
	if err := PrivateDirs(filepath.Dir(path)); err != nil {
		return err
	}
	return WriteReplace(path, data, mode)
}

// WriteReplace is AtomicWrite for a directory that already exists (shared project
// folders keep their own permissions).
func WriteReplace(path string, data []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".orai-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	return SyncDir(filepath.Dir(path))
}

// SyncDir flushes a directory so that a rename or link into it survives a crash; the
// file's own fsync does not cover its directory entry.
// DirSync flushes an open directory; tests replace it to make the flush fail.
var DirSync = func(d *os.File) error { return d.Sync() }

func SyncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	// Some filesystems (network and FUSE mounts) cannot fsync a directory. The write
	// itself succeeded, so that is not a reason to fail it.
	if err := DirSync(d); err != nil && !errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENOTSUP) {
		return err
	}
	return nil
}

func JSONBytes(value any) []byte {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		panic(err) // only plain maps/structs are written
	}
	return append(data, '\n')
}

func WriteJSON(path string, value any) error { return AtomicWrite(path, JSONBytes(value), 0o600) }

// ReadJSON decodes path into a map; a missing file returns (nil, nil).
func ReadJSON(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}

// RoleFiles is the layout of one role inside a project's role-state directory.
type RoleFiles struct {
	Dir, Role string
}

func (f RoleFiles) State() string         { return filepath.Join(f.Dir, f.Role+".json") }
func (f RoleFiles) Lock() string          { return filepath.Join(f.Dir, f.Role+".lock") }
func (f RoleFiles) CodexDelivery() string { return filepath.Join(f.Dir, f.Role+".delivery.json") }
func (f RoleFiles) ClaudeChannel() string { return filepath.Join(f.Dir, f.Role+".channel.json") }

// Notified is the role's notified ledger (one JSON line per announced ID); its one
// rotated copy is the same path with ".1".
func (f RoleFiles) Notified() string { return filepath.Join(f.Dir, f.Role+".notified.jsonl") }

// Hook records the role's last SessionStart hook capture; it outlives launches and --fresh.
func (f RoleFiles) Hook() string { return filepath.Join(f.Dir, f.Role+".hook.json") }

// Turn records how the role's last turn was cut (Interrupt, StopFailure) until a
// later turn of the same session ends normally (Stop).
func (f RoleFiles) Turn() string { return filepath.Join(f.Dir, f.Role+".turn.json") }

// Reminded lists the open requests the Stop hook already reminded the role of (ID → Unix
// seconds); it outlives runs, /clear and --fresh, so none is named twice.
func (f RoleFiles) Reminded() string { return filepath.Join(f.Dir, f.Role+".reminded.json") }

// ChannelLock is held by the one Claude channel that notifies for the role.
func (f RoleFiles) ChannelLock() string { return filepath.Join(f.Dir, f.Role+".channel.lock") }

// ChannelStandby lists the role's other channels, waiting for the lock (pid/nonce → entry).
func (f RoleFiles) ChannelStandby() string {
	return filepath.Join(f.Dir, f.Role+".channel.standby.json")
}

// Delivery is the provider-specific notifier state; readiness is judged per run nonce.
func (f RoleFiles) Delivery(provider string) string {
	if provider == "claude" {
		return f.ClaudeChannel()
	}
	return f.CodexDelivery()
}

// Archive keeps a superseded state (before --fresh or after /clear) in history/.
func (f RoleFiles) Archive(value map[string]any) error {
	name := f.Role + "-" + strconv.FormatInt(time.Now().UnixNano(), 10) + ".json"
	return WriteJSON(filepath.Join(filepath.Dir(f.Dir), "history", name), value)
}

var ErrRunning = errors.New("already running")

// endedRun reports a role whose last run recorded its end (status "stopped"): a lock
// still held then belongs to a process that outlived it, such as a daemon the provider
// started that inherited the lock (#141), not to a run.
func endedRun(f RoleFiles) bool {
	value, err := ReadJSON(f.State())
	if err != nil || value == nil {
		return false
	}
	status, _ := value["status"].(string)
	return status == "stopped"
}

// RoleLock takes the role's exclusive lock. The returned file *is* the lock; the
// launching orai holds it for as long as it waits for the provider. A lock left held
// by a process that outlived an ended run is stale: the lock file is replaced, so the
// leftover keeps an unlinked file and the new run locks the new one.
func RoleLock(f RoleFiles) (*os.File, error) {
	file, err := lockOnce(f)
	if err != nil && errors.Is(err, ErrRunning) && endedRun(f) {
		if rerr := os.Remove(f.Lock()); rerr == nil || errors.Is(rerr, fs.ErrNotExist) {
			return lockOnce(f)
		}
	}
	return file, err
}

func lockOnce(f RoleFiles) (*os.File, error) {
	if err := PrivateDirs(f.Dir); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(f.Lock(), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			hint := "use its existing terminal"
			if value, _ := ReadJSON(f.State()); value != nil {
				if pid, ok := value["owner_pid"].(float64); ok && pid > 0 {
					hint = fmt.Sprintf("use its existing terminal (orai pid %d); if that terminal is gone, end that process", int(pid))
				}
			}
			return nil, fmt.Errorf("%s is %w; %s", f.Role, ErrRunning, hint)
		}
		return nil, err
	}
	return file, nil
}

// Locked reports whether another process holds the role lock.
func Locked(f RoleFiles) bool {
	file, err := os.Open(f.Lock())
	if err != nil {
		return false
	}
	defer file.Close()
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return errors.Is(err, syscall.EWOULDBLOCK) && !endedRun(f)
	}
	_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
	return false
}
