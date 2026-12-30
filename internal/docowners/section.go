package docowners

import (
	"bufio"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"regexp"
	"strings"
	"sync"
	"unicode"
)

var (
	headingLine = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	fenceLine   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
)

// anchor is how a heading is compared: the anchor GitHub gives it, so a table can hold
// the heading as written, without its backquotes, or as a link names it.
func anchor(heading string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(heading)) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r):
			b.WriteRune(r)
		}
	}
	return b.String()
}

// heading is one heading line and the text from it to the next heading of its level or
// above, subsections included.
type heading struct {
	anchor string
	level  int
	start  int
	text   string
}

// headings lists a Markdown text's headings. Lines in code fences are none, and only #
// headings count.
func headings(text string) []heading {
	var all []heading
	fence := ""
	at := 0
	for line := range strings.Lines(text) {
		start := at
		at += len(line)
		first := strings.TrimLeft(line, " ")
		if first == "" || !strings.ContainsRune("#`~", rune(first[0])) {
			continue // most lines: spare them the expressions
		}
		line = strings.TrimRight(line, "\r\n")
		if m := fenceLine.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
				fence = ""
			}
			continue
		}
		if m := headingLine.FindStringSubmatch(line); fence == "" && m != nil {
			all = append(all, heading{anchor: anchor(m[2]), level: len(m[1]), start: start})
		}
	}
	for i := range all {
		end := len(text)
		for _, next := range all[i+1:] {
			if next.level <= all[i].level {
				end = next.start
				break
			}
		}
		all[i].text = strings.TrimSpace(text[all[i].start:end])
	}
	return all
}

// Section returns the part of a Markdown text under a heading, and how many headings
// match; the text is that of the first.
func Section(text, name string) (string, int) {
	want, section, found := anchor(name), "", 0
	for _, h := range headings(text) {
		if h.anchor == want {
			if found++; found == 1 {
				section = h.text
			}
		}
	}
	return section, found
}

// covers reports whether a Docs-Checked value records doc: the same file, and the same
// section unless the value names the whole file.
func covers(value, doc string) bool {
	file, heading, isSection := strings.Cut(value, "#")
	docFile, docHeading, docIsSection := strings.Cut(doc, "#")
	if path.Clean(file) != path.Clean(docFile) {
		return false
	}
	return !isSection || (docIsSection && anchor(heading) == anchor(docHeading))
}

// batch is how many commits of a document are read at first; most sections in use
// changed within them, and more are read only for those that did not.
const batch = 30

// history is what the commits of one document did to its sections. It is read once for
// all the sections a table names, newest first and only as far as one needs it.
type history struct {
	root, file string

	mu      sync.Mutex
	listed  bool
	commits []docCommit
	read    int                          // commits[:read] have their versions in digests
	digests map[string]map[string]digest // by version, then by anchor
}

type digest = [sha256.Size]byte

// docCommit is a commit with the ids of the document's version before and after it.
type docCommit struct{ id, before, after string }

// changed reports whether commit i changed the section: whether its text is not what it
// was in the commit's parent, so moving it or changing the rest of the file does not count.
func (h *history) changed(i int, section string) (bool, error) {
	for i >= h.read {
		next := h.commits[h.read:min(max(batch, 2*h.read), len(h.commits))]
		var names []string
		for _, c := range next {
			for _, version := range []string{c.before, c.after} {
				if _, known := h.digests[version]; !known {
					h.digests[version] = map[string]digest{}
					names = append(names, version)
				}
			}
		}
		err := versions(h.root, names, func(i int, text string) {
			for _, head := range headings(text) {
				if _, twice := h.digests[names[i]][head.anchor]; !twice {
					h.digests[names[i]][head.anchor] = sha256.Sum256([]byte(head.text))
				}
			}
		})
		if err != nil {
			return false, err
		}
		h.read += len(next)
	}
	c := h.commits[i]
	return h.digests[c.before][section] != h.digests[c.after][section], nil
}

// list reads the document's commits.
func (h *history) list() error {
	if h.listed {
		return nil
	}
	out, err := gitIn(h.root, "log", "--no-merges", "--root", "--raw", "--no-abbrev", "--no-renames", "--format=%H", "HEAD", "--", h.file)
	if err != nil {
		return err
	}
	for line := range strings.Lines(out) {
		// "<commit>", then ":<mode> <mode> <before> <after> <status>\t<path>"
		switch fields := strings.Fields(line); {
		case len(fields) == 1:
			h.commits = append(h.commits, docCommit{id: fields[0]})
		case len(fields) > 4 && len(h.commits) > 0:
			c := &h.commits[len(h.commits)-1]
			c.before, c.after = fields[2], fields[3]
		}
	}
	h.listed, h.digests = true, map[string]map[string]digest{}
	return nil
}

// updates are the commits that last changed a section, one per branch merged into HEAD.
func (h *history) updates(name string) ([]string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.list(); err != nil {
		return nil, err
	}
	section := anchor(name)
	var updates []string
	for {
		var outside map[string]bool // the document's commits not in the history of updates
		if len(updates) > 0 {
			out, err := gitIn(h.root, append(append([]string{"rev-list", "--no-merges", "HEAD", "--not"}, updates...), "--", h.file)...)
			if err != nil {
				return nil, err
			}
			outside = map[string]bool{}
			for _, id := range strings.Fields(out) {
				outside[id] = true
			}
		}
		found := ""
		for i, left := 0, len(outside); i < len(h.commits) && found == "" && (outside == nil || left > 0); i++ {
			if outside != nil {
				if !outside[h.commits[i].id] {
					continue
				}
				left--
			}
			if is, err := h.changed(i, section); err != nil {
				return nil, err
			} else if is {
				found = h.commits[i].id
			}
		}
		if found == "" {
			return updates, nil
		}
		updates = append(updates, found)
	}
}

// versions passes the texts of the objects names name to use, by index. One that is not
// there, such as the version before the document existed, is left out.
func versions(root string, names []string, use func(i int, text string)) error {
	cmd := exec.Command("git", "--no-optional-locks", "-C", root, "cat-file", "--batch")
	cmd.Stdin = strings.NewReader(strings.Join(names, "\n") + "\n")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	in := bufio.NewReader(stdout)
	for i := range names {
		line, err := in.ReadString('\n')
		if err != nil {
			return errors.Join(fmt.Errorf("git cat-file: %v", err), cmd.Wait())
		}
		var id, kind string
		var size int64
		if n, _ := fmt.Sscan(line, &id, &kind, &size); n != 3 {
			continue // "<name> missing"
		}
		text, err := io.ReadAll(io.LimitReader(in, size))
		if err != nil {
			return errors.Join(err, cmd.Wait())
		}
		_, _ = in.Discard(1) // the line break after it
		use(i, string(text))
	}
	return cmd.Wait()
}
