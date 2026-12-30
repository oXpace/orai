package job

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

// A job hands its task these besides EnvJob: its ID and the slot files it holds (its
// lane's, then its resources', joined as in PATH), so `orai job detach` can start what
// must outlive the job without them.
const (
	EnvJobID   = "ORAI_JOB_ID"
	EnvJobSlot = "ORAI_JOB_SLOT"
)

// maxFDScan bounds the descriptors Detach looks at; RLIMIT_NOFILE may be huge.
const maxFDScan = 65536

// Detached is one entry of .orai/jobs/<ID>/detached.json.
type Detached struct {
	PID       int      `json:"pid"`
	Argv      []string `json:"argv"`
	StartedAt string   `json:"started_at"`
	Log       string   `json:"log"`
	// Alive is filled in when a job is shown, not stored.
	Alive *bool `json:"alive,omitempty"`
}

func detachedFile(p *project.Project, id string) string {
	return filepath.Join(recordDir(p, id), "detached.json")
}

// Detach starts argv outside the slot of the job it is called from: in a session of its
// own, without input, its output going to logPath (the job's detached.log when ""). The
// job is the one in the environment (EnvJob, EnvJobID), wherever the task has moved to.
func Detach(argv []string, logPath string) (Detached, error) {
	root, id := os.Getenv(EnvJob), os.Getenv(EnvJobID)
	if root == "" {
		return Detached{}, &UsageError{"orai job detach runs only inside a job's task (" + EnvJob + " is not set)"}
	}
	if !idPattern.MatchString(id) {
		return Detached{}, &UsageError{fmt.Sprintf("orai job detach needs the job's %s (got %q)", EnvJobID, id)}
	}
	if len(argv) == 0 {
		return Detached{}, &UsageError{"usage: orai job detach [--log FILE] -- COMMAND [ARGS...]"}
	}
	p, err := project.Load(root)
	if err != nil {
		return Detached{}, err
	}
	if _, err := os.Stat(recordDir(p, id)); err != nil {
		return Detached{}, fmt.Errorf("job %s: %v", id, err)
	}
	for _, slot := range filepath.SplitList(os.Getenv(EnvJobSlot)) {
		if err := keepFromChildren(slot); err != nil {
			return Detached{}, err
		}
	}
	if logPath == "" {
		logPath = filepath.Join(recordDir(p, id), "detached.log")
	} else if logPath, err = filepath.Abs(logPath); err != nil {
		return Detached{}, err
	}
	logFile, err := os.OpenFile(logPath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return Detached{}, err
	}
	defer logFile.Close()
	devnull, err := os.Open(os.DevNull)
	if err != nil {
		return Detached{}, err
	}
	defer devnull.Close()
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = devnull, logFile, logFile
	cmd.Env = withoutJobEnv(os.Environ())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return Detached{}, err
	}
	d := Detached{PID: cmd.Process.Pid, Argv: argv, StartedAt: stamp(Now()), Log: logPath}
	_ = cmd.Process.Release()
	return d, addDetached(p, id, d)
}

// keepFromChildren marks every descriptor open on the file at path close-on-exec, found
// by device and inode rather than by number: the task may have moved it.
func keepFromChildren(path string) error {
	var want syscall.Stat_t
	if err := syscall.Stat(path, &want); err != nil {
		return fmt.Errorf("job slot %s: %v", path, err)
	}
	limit := maxFDScan
	var rl syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rl); err == nil && rl.Cur < uint64(limit) {
		limit = int(rl.Cur)
	}
	for fd := 3; fd < limit; fd++ {
		var st syscall.Stat_t
		if syscall.Fstat(fd, &st) == nil && st.Dev == want.Dev && st.Ino == want.Ino {
			syscall.CloseOnExec(fd)
		}
	}
	return nil
}

// withoutJobEnv drops what marks a process as part of a job: what is detached is not.
func withoutJobEnv(env []string) []string {
	var out []string
	for _, kv := range env {
		if name, _, _ := strings.Cut(kv, "="); name == EnvJob || strings.HasPrefix(name, EnvJob+"_") {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// addDetached appends d to the job's list; several detaches may write at once.
func addDetached(p *project.Project, id string, d Detached) error {
	lock, err := openLock(filepath.Join(recordDir(p, id), "detached.lock"))
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	list, err := loadDetached(p, id)
	if err != nil {
		return err
	}
	return state.WriteJSON(detachedFile(p, id), append(list, d))
}

func loadDetached(p *project.Project, id string) ([]Detached, error) {
	data, err := os.ReadFile(detachedFile(p, id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var list []Detached
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("%s: %v", detachedFile(p, id), err)
	}
	return list, nil
}

func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// detachedPIDs is the processes the job detached: its cancel and limit leave them be.
func detachedPIDs(p *project.Project, id string) map[int]bool {
	list, _ := loadDetached(p, id)
	pids := map[int]bool{}
	for _, d := range list {
		pids[d.PID] = true
	}
	return pids
}

// HeldBy names the processes holding the slot at path ("pid 123 (qemu), ..."), leaving
// out this process and the Orai of every job under way (they open slots to wait on
// them). "" when none is found; an error when lsof cannot say.
func HeldBy(p *project.Project, path string) (string, error) {
	all, err := lsofHolders(path)
	if err != nil {
		return "", err
	}
	skip := oraiPIDs(p)
	var pids []int
	for _, pid := range all {
		if !skip[pid] {
			skip[pid] = true
			pids = append(pids, pid)
		}
	}
	if len(pids) == 0 {
		return "", nil
	}
	sort.Ints(pids)
	names, err := commands(pids)
	parts := make([]string, len(pids))
	for i, pid := range pids {
		parts[i] = fmt.Sprintf("pid %d", pid)
		if name := names[pid]; name != "" {
			parts[i] += " (" + name + ")"
		} else if err != nil {
			parts[i] += " (name unknown: " + err.Error() + ")"
		}
	}
	return strings.Join(parts, ", "), nil
}

// oraiPIDs is this process and the Orai of every job under way: they open slots to wait
// on them, so they never count as what holds one.
func oraiPIDs(p *project.Project) map[int]bool {
	skip := map[int]bool{os.Getpid(): true}
	if views, err := List(p); err == nil {
		for _, v := range views {
			if !Terminal(v.Status) {
				skip[idPID(v.ID)] = true
			}
		}
	}
	return skip
}

// idPID is the Orai process a job ID was made in (<stamp>_pid<pid>_<hex>).
func idPID(id string) int {
	_, rest, _ := strings.Cut(id, "_pid")
	pid, _ := strconv.Atoi(strings.SplitN(rest, "_", 2)[0])
	return pid
}

// commands is each pid's command name, by ps; a pid that is gone has none.
func commands(pids []int) (map[int]string, error) {
	args := []string{"-o", "pid=,comm="}
	for _, pid := range pids {
		args = append(args, "-p", strconv.Itoa(pid))
	}
	out, err := exec.Command("ps", args...).Output()
	if err != nil && len(out) == 0 && !foundNone(out, err) {
		return nil, toolError("ps", err)
	}
	names := map[int]string{}
	for _, line := range strings.Split(string(out), "\n") {
		pidText, name, ok := strings.Cut(strings.TrimSpace(line), " ")
		if pid, err := strconv.Atoi(pidText); ok && err == nil {
			names[pid] = filepath.Base(strings.TrimSpace(name))
		}
	}
	return names, nil
}

// SlotAdvice says what holds a slot that a job left behind and what to do about it.
func SlotAdvice(p *project.Project, path, id string) string {
	held, err := HeldBy(p, path)
	if err != nil {
		held = "a process Orai cannot name (" + err.Error() + "; find it with: lsof " + path + ")"
	} else if held == "" {
		held = "a process (find it with: lsof " + path + ")"
	}
	text := "held by " + held + "; if it must outlive the job, start it in the task with `orai job detach -- COMMAND`"
	if id != "" {
		text += "; to end it: " + p.Next.Command("orai job cancel "+id)
	}
	return text
}
