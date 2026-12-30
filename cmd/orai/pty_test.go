package main

import (
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// terminal runs a program on a pseudo terminal, answers what a terminal answers, and
// keeps what the program wrote. It is a small part of a terminal: enough for Codex's TUI
// to start and take keys, not enough to know what is on the screen.
type terminal struct {
	cmd  *exec.Cmd
	pty  *os.File
	done chan struct{}
	err  error

	mu  sync.Mutex
	out strings.Builder
}

func ioctl(f *os.File, request uintptr, arg unsafe.Pointer) error {
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), request, uintptr(arg)); errno != 0 {
		return errno
	}
	return nil
}

// openPTY returns both ends of a new pseudo terminal, 120 columns by 40 rows. The standard
// library has none; macOS is what these tests run on.
func openPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	pty, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	switch runtime.GOOS {
	case "darwin":
		const grant, unlock, getName = 0x20007454, 0x20007452, 0x40807453 // TIOCPTYGRANT, TIOCPTYUNLK, TIOCPTYGNAME
		var buf [128]byte
		for _, step := range []struct {
			request uintptr
			arg     unsafe.Pointer
		}{{grant, nil}, {unlock, nil}, {getName, unsafe.Pointer(&buf)}} {
			if err := ioctl(pty, step.request, step.arg); err != nil {
				t.Fatal(err)
			}
		}
		name, _, _ = strings.Cut(string(buf[:]), "\x00")
	default:
		t.Skipf("no pseudo terminal support for %s in this test", runtime.GOOS)
	}
	tty, err := os.OpenFile(name, os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	size := [4]uint16{40, 120}
	if err := ioctl(tty, syscall.TIOCSWINSZ, unsafe.Pointer(&size)); err != nil {
		t.Fatal(err)
	}
	return pty, tty
}

// startTerminal starts cmd on its own terminal and session. The test's end kills its
// process group.
func startTerminal(t *testing.T, cmd *exec.Cmd) *terminal {
	t.Helper()
	pty, tty := openPTY(t)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	tty.Close()
	term := &terminal{cmd: cmd, pty: pty, done: make(chan struct{})}
	go term.read()
	go func() { term.err = cmd.Wait(); close(term.done) }()
	t.Cleanup(func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-term.done
		pty.Close()
	})
	return term
}

// queries a TUI asks its terminal at the start, and an answer to each.
var queries = map[string]string{
	"\x1b[6n":   "\x1b[1;1R",                        // cursor position
	"\x1b[c":    "\x1b[?62c",                        // device attributes
	"\x1b]10;?": "\x1b]10;rgb:ffff/ffff/ffff\x1b\\", // foreground color
	"\x1b]11;?": "\x1b]11;rgb:0000/0000/0000\x1b\\", // background color
}

func (term *terminal) read() {
	buf := make([]byte, 32*1024)
	for {
		n, err := term.pty.Read(buf)
		if n > 0 {
			text := string(buf[:n])
			term.mu.Lock()
			term.out.WriteString(text)
			term.mu.Unlock()
			for ask, answer := range queries {
				for range strings.Count(text, ask) {
					_, _ = term.pty.WriteString(answer)
				}
			}
		}
		if err != nil {
			return
		}
	}
}

func (term *terminal) keys(text string) { _, _ = term.pty.WriteString(text) }

var escapes = regexp.MustCompile("\x1b\\][^\x07\x1b]*(?:\x07|\x1b\\\\)|\x1b[\\[?][0-9;:?<>=]*[ -/]*[@-~]|\x1b[()][A-Z0-9]|\x1b.")

// text is everything written so far without escape sequences and spaces: a TUI moves the
// cursor over blanks instead of writing them.
func (term *terminal) text() string {
	term.mu.Lock()
	defer term.mu.Unlock()
	return strings.Join(strings.Fields(escapes.ReplaceAllString(term.out.String(), " ")), "")
}

func (term *terminal) ended(d time.Duration) bool {
	select {
	case <-term.done:
		return true
	case <-time.After(d):
		return false
	}
}

// last is the end of text, for a failure message.
func (term *terminal) last() string {
	text := []rune(term.text())
	return "screen: …" + string(text[max(0, len(text)-600):])
}
