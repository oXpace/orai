package job

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// Source is the code a job ran on: the worktree's HEAD and a hash of everything Git
// does not ignore, committed or not.
type Source struct {
	Head string `json:"head"`
	Hash string `json:"hash"`
}

var errNotGit = errors.New("not a Git worktree")

// gitOut runs git read-only: GIT_OPTIONAL_LOCKS=0 keeps it from refreshing the index.
func gitOut(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// worktreeTop returns the top of the Git worktree holding dir, or errNotGit.
func worktreeTop(dir string) (string, error) {
	cmd := exec.Command("git", "-C", dir, "rev-parse", "--is-inside-work-tree")
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != "true" {
		return "", errNotGit
	}
	out, err := gitOut(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Snapshot hashes the worktree holding dir. It returns (nil, nil) outside Git and an
// error when Git is there but cannot be read.
// snapshot is Snapshot as Run calls it; tests slow it down.
var snapshot = Snapshot

func Snapshot(dir string) (*Source, error) {
	top, err := worktreeTop(dir)
	if errors.Is(err, errNotGit) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	head := ""
	if out, err := gitOut(top, "rev-parse", "--verify", "-q", "HEAD^{commit}"); err == nil {
		head = strings.TrimSpace(string(out))
	}
	sum := sha256.New()
	fmt.Fprintf(sum, "head %s\x00", head)
	var tracked []string
	if head != "" {
		diff, err := gitOut(top, "diff", "--no-ext-diff", "--no-textconv", "--binary", "HEAD")
		if err != nil {
			return nil, err
		}
		sum.Write(diff)
	} else {
		out, err := gitOut(top, "ls-files", "-z")
		if err != nil {
			return nil, err
		}
		tracked = split(out)
	}
	out, err := gitOut(top, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	for _, path := range append(tracked, split(out)...) {
		fmt.Fprintf(sum, "\x00file %s\x00", path)
		if err := hashFile(sum, filepath.Join(top, path)); err != nil {
			return nil, err
		}
	}
	return &Source{Head: head, Hash: hex.EncodeToString(sum.Sum(nil))}, nil
}

// hashFile streams a file into sum; a missing file, a directory (nested repository)
// or another non-regular entry is hashed by what it is.
func hashFile(sum io.Writer, path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		_, err = sum.Write([]byte("missing"))
		return err
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		_, err = fmt.Fprintf(sum, "%v", info.Mode().Type())
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(sum, f)
	return err
}

func split(out []byte) []string {
	var paths []string
	for _, p := range strings.Split(string(out), "\x00") {
		if p != "" {
			paths = append(paths, p)
		}
	}
	sort.Strings(paths)
	return paths
}
