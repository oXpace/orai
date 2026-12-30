// Package docowners reports documents that may be out of date: orai.toml's
// [docs.owners] maps path patterns to the documents that describe them, and a document
// whose paths changed after it was last updated or checked is named. It only reads git;
// it never edits.
package docowners

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// Component is the doctor line.
const Component = "docs.stale"

// gitIn runs git in dir and returns its trimmed output. Several run at once, so none may
// take the index lock to refresh it.
func gitIn(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"--no-optional-locks", "-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// Stale is one document whose paths changed after it did.
type Stale struct {
	Doc string `json:"doc"`
	// Paths are the patterns that changed; Commits counts the commits that touch them and
	// that neither an update nor a check of the document covers, and Uncommitted says they
	// also have uncommitted changes.
	Paths       []string `json:"paths"`
	Commits     int      `json:"commits"`
	Uncommitted bool     `json:"uncommitted,omitempty"`
}

// Unchecked is a document that could not be compared, and why.
type Unchecked struct {
	Doc    string `json:"doc"`
	Reason string `json:"reason"`
}

// Report is what comparing the whole table found.
type Report struct {
	Stale []Stale
	// Unmatched are the patterns that match no file; Unchecked the documents that could
	// not be compared. Either means the table, not the documents, needs a look.
	Unmatched []string
	Unchecked []Unchecked
}

// Find compares each owned document with its paths. A change counts as covered when the
// document's last commit, or a commit that records it as checked (checkedIn), has it in
// its history; a document with uncommitted changes of its own is being updated. What
// cannot be compared is named and leaves the rest compared. An owned document may be a
// section of a file ("docs/x.md#Heading"); changes to the paths in ignore do not count.
func Find(root string, owners map[string][]string, ignore []string) (Report, error) {
	return find(root, owners, ignore, nil)
}

// find is Find for the changes outside the history of the commits in bases.
func find(root string, owners map[string][]string, ignore, bases []string) (Report, error) {
	if shallow, err := gitIn(root, "rev-parse", "--is-shallow-repository"); err != nil {
		return Report{}, fmt.Errorf("not a git checkout")
	} else if shallow == "true" {
		return Report{}, fmt.Errorf("the checkout is shallow, so the history to compare with is missing")
	}
	r := Report{Stale: []Stale{}, Unmatched: []string{}, Unchecked: []Unchecked{}}
	patterns := slices.Sorted(maps.Keys(owners))
	byDoc := map[string][]string{}
	for _, pattern := range patterns {
		for _, doc := range owners[pattern] {
			byDoc[doc] = append(byDoc[doc], pattern)
		}
	}
	docs := slices.Sorted(maps.Keys(byDoc))
	files, fileErrs := each(patterns, func(pattern string) (string, error) {
		return gitIn(root, append([]string{"ls-files", "--cached", "--others", "--exclude-standard", "--"}, specs(pattern, ignore)...)...)
	})
	for i, pattern := range patterns {
		if fileErrs[i] != nil {
			return Report{}, fmt.Errorf("git ls-files %s: %v", pattern, fileErrs[i])
		} else if files[i] == "" {
			r.Unmatched = append(r.Unmatched, pattern)
		}
	}
	histories := map[string]*history{}
	for _, doc := range docs {
		file, _, _ := strings.Cut(doc, "#")
		if histories[file] == nil {
			histories[file] = &history{root: root, file: file}
		}
	}
	found, errs := each(docs, func(doc string) (Stale, error) {
		file, _, _ := strings.Cut(doc, "#")
		return compare(root, doc, byDoc[doc], ignore, bases, histories[file])
	})
	for i, doc := range docs {
		if errs[i] != nil {
			r.Unchecked = append(r.Unchecked, Unchecked{Doc: doc, Reason: errs[i].Error()})
		} else if len(found[i].Paths) > 0 {
			r.Stale = append(r.Stale, found[i])
		}
	}
	return r, nil
}

// each runs f for every item, eight at a time: nearly all of the time is git starting.
func each[T any](items []string, f func(string) (T, error)) ([]T, []error) {
	out, errs := make([]T, len(items)), make([]error, len(items))
	slots := make(chan struct{}, 8)
	var all sync.WaitGroup
	for i, item := range items {
		slots <- struct{}{}
		all.Go(func() {
			defer func() { <-slots }()
			out[i], errs[i] = f(item)
		})
	}
	all.Wait()
	return out, errs
}

// specs are the pathspecs of a pattern without the ignored paths.
func specs(pattern string, ignore []string) []string {
	out := []string{":(glob)" + pattern}
	for _, skip := range ignore {
		out = append(out, ":(glob,exclude)"+skip)
	}
	return out
}

// compare is one document against its patterns; the error says why it cannot be made.
func compare(root, doc string, patterns, ignore, bases []string, h *history) (Stale, error) {
	s := Stale{Doc: doc}
	file, heading, isSection := strings.Cut(doc, "#")
	// Git still finds the last commit of a document that was renamed or deleted.
	text, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, fs.ErrNotExist) {
		return s, errors.New("does not exist")
	} else if err != nil && isSection {
		return s, err // a document may be a folder, but a folder has no sections
	}
	section := ""
	if isSection {
		var found int
		if section, found = Section(string(text), heading); found == 0 {
			return s, errors.New("has no such heading")
		} else if found > 1 {
			return s, fmt.Errorf("matches %d headings", found)
		}
	}
	dirty, err := gitIn(root, "status", "--porcelain", "--", file)
	if err != nil {
		return s, fmt.Errorf("git status: %v", err)
	}
	var covered []string
	if isSection {
		if dirty != "" {
			committed, was := false, ""
			err := versions(root, []string{"HEAD:./" + file}, func(_ int, text string) {
				committed = true
				was, _ = Section(text, heading)
			})
			if err != nil {
				return s, err
			} else if !committed {
				return s, errors.New("is not committed")
			} else if was != section {
				return s, nil
			}
		}
		covered, err = h.updates(heading)
	} else {
		covered, err = updatesOf(root, file)
	}
	if err != nil {
		return s, fmt.Errorf("git log: %v", err)
	}
	if len(covered) == 0 {
		return s, errors.New("is not committed")
	}
	if dirty != "" && !isSection {
		return s, nil
	}
	covered = append(covered, bases...)
	trailers := false
	for _, pattern := range patterns {
		n, err := commitsSince(root, covered, specs(pattern, ignore))
		if err == nil && n > 0 && !trailers {
			// Read only when there is something to clear, once per document.
			trailers = true
			var checked []string
			if checked, err = checkedIn(root, covered, doc); err == nil && len(checked) > 0 {
				covered = append(covered, checked...)
				n, err = commitsSince(root, covered, specs(pattern, ignore))
			}
		}
		if err != nil {
			return s, fmt.Errorf("git: %v", err)
		}
		dirty, err := gitIn(root, append([]string{"status", "--porcelain", "--"}, specs(pattern, ignore)...)...)
		if err != nil {
			return s, fmt.Errorf("git status %s: %v", pattern, err)
		}
		if n == 0 && dirty == "" {
			continue
		}
		s.Paths = append(s.Paths, pattern)
		s.Commits += n
		s.Uncommitted = s.Uncommitted || dirty != ""
	}
	return s, nil
}

// updatesOf is the document's last commit. When that is a merge of branches that both
// changed the document, it is the commits it merged: a merge reads no code.
func updatesOf(root, doc string) ([]string, error) {
	out, err := gitIn(root, "log", "-1", "--format=%H %P", "--", doc)
	if err != nil || out == "" {
		return nil, err
	}
	commits := strings.Fields(out) // the commit, then its parents
	if len(commits) <= 2 {
		return commits[:1], nil
	}
	// The newest hundred hold the last ones of every branch merged there.
	out, err = gitIn(root, "log", "-100", "--no-merges", "--format=%H", commits[0], "--", doc)
	return strings.Fields(out), err
}

// commitsSince counts the commits that touch what specs match and are in no covered
// commit's history. Commits on merged branches need no order between them this way. Merges are
// left out: what they bring in is counted by its own commits.
func commitsSince(root string, covered, specs []string) (int, error) {
	args := append([]string{"rev-list", "--count", "--no-merges", "HEAD", "--not"}, covered...)
	count, err := gitIn(root, append(append(args, "--"), specs...)...)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(count)
}

// CheckedTrailer records in a commit message that a document was read against the code up
// to that commit and needed no change; the record of a file covers its sections. Git
// reads trailers from the last paragraph only.
const CheckedTrailer = "Docs-Checked"

// checkedIn lists the commits whose trailers record doc as checked, leaving out those in
// a covered commit's history: they change nothing.
func checkedIn(root string, covered []string, doc string) ([]string, error) {
	args := []string{"log", "--format=%x1e%H%n%(trailers:key=" + CheckedTrailer + ",valueonly)", "HEAD", "--not"}
	out, err := gitIn(root, append(args, covered...)...)
	if err != nil {
		return nil, err
	}
	var commits []string
	for _, entry := range strings.Split(out, "\x1e") {
		sha, values, _ := strings.Cut(entry, "\n")
		for _, value := range strings.Split(values, "\n") {
			if value = strings.TrimSpace(value); value != "" && covers(value, doc) {
				commits = append(commits, sha)
				break
			}
		}
	}
	return commits, nil
}

// table is the table of the checkout in dir, one of p's: its own orai.toml, whose
// documents it names, or p's when dir is p's folder.
func table(p *project.Project, dir string) (*config.Config, error) {
	if dir == p.Root {
		return p.Config, nil
	}
	return config.Load(filepath.Join(dir, project.ConfigName))
}

// InThisWork names the documents that describe what the work in dir, a checkout of p,
// changed and that were neither updated nor recorded as checked since. The work is what
// HEAD and the uncommitted changes have beyond the remote's default branch and, in a
// worktree, beyond what the main checkout has checked out. With neither to compare with,
// or when anything fails, it names nothing: this is a reminder, doctor says the rest.
func InThisWork(p *project.Project, dir string) []string {
	cfg, err := table(p, dir)
	if err != nil || len(cfg.DocOwners) == 0 {
		return nil
	}
	var bases []string
	if base, err := gitIn(dir, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/HEAD^{commit}"); err == nil {
		bases = append(bases, base)
	}
	if dir != p.Root {
		if base, err := gitIn(p.Root, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err == nil {
			bases = append(bases, base)
		}
	}
	if len(bases) == 0 {
		return nil
	}
	// Only the patterns this work touched are worth comparing with their documents.
	patterns := slices.Sorted(maps.Keys(cfg.DocOwners))
	touched, _ := each(patterns, func(pattern string) (bool, error) {
		n, err := commitsSince(dir, bases, specs(pattern, cfg.DocIgnore))
		if err != nil || n > 0 {
			return n > 0, err
		}
		dirty, err := gitIn(dir, append([]string{"status", "--porcelain", "--"}, specs(pattern, cfg.DocIgnore)...)...)
		return dirty != "", err
	})
	owners := map[string][]string{}
	for i, pattern := range patterns {
		if touched[i] {
			owners[pattern] = cfg.DocOwners[pattern]
		}
	}
	if len(owners) == 0 {
		return nil
	}
	r, err := find(dir, owners, cfg.DocIgnore, bases)
	if err != nil {
		return nil
	}
	var docs []string
	for _, s := range r.Stale {
		docs = append(docs, s.Doc)
	}
	return docs
}

// Check is the docs.stale line for the checkout in dir, one of p's: a role edits code and
// documents in its own worktree. It is advice and never changes doctor's exit code: a
// stale document is a healthy line with a next step, and a table that names what is not
// there, or anything else that keeps a comparison from being made, is "not checked".
func Check(p *project.Project, dir string) doctor.Check {
	in := ""
	if dir != p.Root {
		in = " (in " + dir + ")"
	}
	cfg, err := table(p, dir)
	if err != nil {
		return doctor.New(Component, doctor.NotChecked, "cannot compare"+in+": "+err.Error(), "")
	}
	owners := cfg.DocOwners
	if len(owners) == 0 {
		return doctor.New(Component, doctor.NotChecked, "orai.toml has no [docs.owners]",
			"to be told when code changes and the documents that describe it do not, map paths to documents under [docs.owners] in orai.toml (`orai setup --help`)")
	}
	r, err := Find(dir, owners, cfg.DocIgnore)
	if err != nil {
		return doctor.New(Component, doctor.NotChecked, "cannot compare"+in+": "+err.Error(), "")
	}
	status := doctor.Healthy
	var reasons, steps []string
	if len(r.Unmatched)+len(r.Unchecked) > 0 {
		status = doctor.NotChecked
		var wrong []string
		for _, pattern := range r.Unmatched {
			wrong = append(wrong, strconv.Quote(pattern)+" matches no file")
		}
		for _, u := range r.Unchecked {
			wrong = append(wrong, u.Doc+" "+u.Reason)
		}
		text := "[docs.owners] cannot be compared in full: " + strings.Join(wrong, "; ")
		reasons = append(reasons, text)
		steps = append(steps, text+" (correct the table in orai.toml, or commit the document)")
	}
	if len(r.Stale) > 0 {
		var names, why []string
		for _, s := range r.Stale {
			names = append(names, s.Doc)
			why = append(why, s.why())
		}
		reasons = append(reasons, fmt.Sprintf("%d documents may be out of date: %s", len(r.Stale), strings.Join(names, ", ")))
		steps = append(steps, "read and correct "+strings.Join(why, "; ")+
			". When nothing needs correcting, record it in a commit: `git commit --trailer '"+CheckedTrailer+": <document>'` (--allow-empty when there is nothing else to commit)")
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "owned documents were updated or checked after their paths changed")
	}
	return doctor.New(Component, status, strings.Join(reasons, "; ")+in, strings.Join(steps, "; ")).
		WithDetail(map[string]any{"stale": r.Stale, "unmatched": r.Unmatched, "unchecked": r.Unchecked})
}

// why is the document with the paths that changed since, for people.
func (s Stale) why() string {
	var why []string
	switch {
	case s.Commits == 1:
		why = append(why, "1 commit")
	case s.Commits > 1:
		why = append(why, fmt.Sprintf("%d commits", s.Commits))
	}
	if s.Uncommitted {
		why = append(why, "uncommitted changes")
	}
	return fmt.Sprintf("%s (%s changed since: %s)", s.Doc, strings.Join(s.Paths, ", "), strings.Join(why, " and "))
}
