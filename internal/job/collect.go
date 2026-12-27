package job

import (
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/project"
)

// Limits of what [jobs] collect copies for one job.
var (
	CollectMaxFiles = 1000
	CollectMaxBytes = int64(64 << 20)
)

// Process is a process a job's task left running.
type Process struct {
	PID     int    `json:"pid"`
	Command string `json:"command,omitempty"`
}

// globPattern turns a collect pattern into a regular expression over slash paths: * and
// ? stay within a folder, ** spans folders.
func globPattern(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	p := filepath.ToSlash(pattern)
	for i := 0; i < len(p); i++ {
		switch c := p[i]; {
		case c == '*' && i+1 < len(p) && p[i+1] == '*':
			i++
			if i+1 < len(p) && p[i+1] == '/' {
				i++
				b.WriteString("(?:.*/)?")
			} else {
				b.WriteString(".*")
			}
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		case c == '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("unclosed [ in %q", pattern)
			}
			b.WriteString(p[i : i+end+1])
			i += end
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// literalRoot is the folder a pattern can match under: its leading segments without
// glob characters ("build/test-results" for "build/test-results/**/*.xml").
func literalRoot(pattern string) string {
	var lead []string
	for _, seg := range strings.Split(filepath.ToSlash(pattern), "/") {
		if strings.ContainsAny(seg, "*?[") {
			break
		}
		lead = append(lead, seg)
	}
	return filepath.FromSlash(strings.Join(lead, "/"))
}

// matching walks the files under cwd that match patterns, by slash path. It walks only
// the folders the patterns can match under, and skips .git and the project's .orai.
func matching(p *project.Project, cwd string, patterns []string) map[string]fs.FileInfo {
	found := map[string]fs.FileInfo{}
	var res []*regexp.Regexp
	for _, pattern := range patterns {
		if re, err := globPattern(pattern); err == nil { // collect reports a bad one
			res = append(res, re)
		}
	}
	visit := func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != cwd && (d.Name() == ".git" || path == p.StateDir()) {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(cwd, path)
		rel = filepath.ToSlash(rel)
		if !slices.ContainsFunc(res, func(re *regexp.Regexp) bool { return re.MatchString(rel) }) {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
			found[rel] = info
		}
		return nil
	}
	walked := map[string]bool{}
	for _, pattern := range patterns {
		root := filepath.Join(cwd, literalRoot(pattern))
		if !walked[root] {
			walked[root] = true
			_ = filepath.WalkDir(root, visit)
		}
	}
	return found
}

// collect copies the files that match patterns and are new or changed since before, what
// matched right before the task started, into the job's files folder, within the limits.
// Times are compared with each other and never with the clock: a file's may be cut to
// whole seconds (#199).
func collect(p *project.Project, r *Record, patterns []string, before map[string]fs.FileInfo) (dir string, files []string, note string) {
	for _, pattern := range patterns {
		if _, err := globPattern(pattern); err != nil {
			return "", nil, err.Error()
		}
	}
	dir = filepath.Join(recordDir(p, r.ID), "files")
	var total int64
	var skipped []string
	after := matching(p, r.Cwd, patterns)
	for _, rel := range slices.Sorted(maps.Keys(after)) {
		info := after[rel]
		if old := before[rel]; old != nil && old.ModTime().Equal(info.ModTime()) && old.Size() == info.Size() && os.SameFile(old, info) {
			continue
		}
		if len(files) >= CollectMaxFiles || total+info.Size() > CollectMaxBytes {
			skipped = append(skipped, rel)
			continue
		}
		if err := copyFile(filepath.Join(r.Cwd, filepath.FromSlash(rel)), filepath.Join(dir, filepath.FromSlash(rel))); err != nil {
			skipped = append(skipped, rel+" ("+err.Error()+")")
			continue
		}
		total += info.Size()
		files = append(files, rel)
	}
	if len(skipped) > 0 {
		note = fmt.Sprintf("%d file(s) not copied (limit %d files, %s): %s", len(skipped), CollectMaxFiles,
			Size(CollectMaxBytes), strings.Join(first(skipped, 5), ", "))
	}
	if len(files) == 0 {
		dir = ""
	}
	return dir, files, note
}

func first(items []string, n int) []string {
	if len(items) > n {
		return append(items[:n:n], "…")
	}
	return items
}

func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// leftovers are the processes seen under the task while it ran (pid → process group)
// that still live in the same group, and the live members of the groups seen, other
// than what the job detached. Seen once per Poll: a child that started and left its
// group between two looks is not known.
func leftovers(p *project.Project, id string, seen map[int]int) ([]Process, error) {
	if len(seen) == 0 {
		return nil, nil
	}
	table, err := processes()
	if err != nil {
		return nil, err
	}
	detached := detachedPIDs(p, id)
	groups := map[int]bool{}
	for _, g := range seen {
		groups[g] = true
	}
	var pids []int
	for pid, pp := range table {
		if detached[pid] || pid == os.Getpid() {
			continue
		}
		if g, ok := seen[pid]; (ok && pp[1] == g) || (groups[pp[1]] && !detached[pp[1]]) {
			pids = append(pids, pid)
		}
	}
	if len(pids) == 0 {
		return nil, nil
	}
	sort.Ints(pids)
	names, _ := commands(pids) // without a name the pid still says it
	out := make([]Process, len(pids))
	for i, pid := range pids {
		out[i] = Process{PID: pid, Command: names[pid]}
	}
	return out, nil
}
