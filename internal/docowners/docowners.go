// Package docowners reports documents that may be out of date: orai.toml's
// [docs.owners] maps path patterns to the documents that describe them, and a document
// whose paths changed after it last did is named. It only reads git; it never edits.
package docowners

import (
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// Component is the doctor line.
const Component = "docs.stale"

// gitIn runs git in dir and returns its trimmed output; tests replace it.
var gitIn = func(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(out)), err
}

// Stale is one document whose paths changed after it did.
type Stale struct {
	Doc string `json:"doc"`
	// Paths are the patterns that changed; Commits counts commits since the document's
	// last one that touch them, and Uncommitted says they also have uncommitted changes.
	Paths       []string `json:"paths"`
	Commits     int      `json:"commits"`
	Uncommitted bool     `json:"uncommitted,omitempty"`
}

// Find compares each owned document with its paths. A document counts as updated when
// it has uncommitted changes of its own.
func Find(root string, owners map[string][]string) ([]Stale, error) {
	if shallow, err := gitIn(root, "rev-parse", "--is-shallow-repository"); err != nil {
		return nil, fmt.Errorf("not a git checkout")
	} else if shallow == "true" {
		return nil, fmt.Errorf("the checkout is shallow, so the history to compare with is missing")
	}
	byDoc := map[string][]string{}
	for pattern, docs := range owners {
		for _, doc := range docs {
			byDoc[doc] = append(byDoc[doc], pattern)
		}
	}
	docs := make([]string, 0, len(byDoc))
	for doc := range byDoc {
		docs = append(docs, doc)
	}
	sort.Strings(docs)
	var stale []Stale
	for _, doc := range docs {
		patterns := byDoc[doc]
		sort.Strings(patterns)
		last, err := gitIn(root, "log", "-1", "--format=%H", "--", doc)
		if err != nil {
			return nil, fmt.Errorf("git log %s: %v", doc, err)
		}
		if last == "" {
			return nil, fmt.Errorf("%s is not committed", doc)
		}
		if dirty, _ := gitIn(root, "status", "--porcelain", "--", doc); dirty != "" {
			continue
		}
		s := Stale{Doc: doc}
		for _, pattern := range patterns {
			spec := ":(glob)" + pattern
			count, err := gitIn(root, "rev-list", "--count", last+"..HEAD", "--", spec)
			if err != nil {
				return nil, fmt.Errorf("git rev-list %s: %v", pattern, err)
			}
			n, _ := strconv.Atoi(count)
			dirty, _ := gitIn(root, "status", "--porcelain", "--", spec)
			if n == 0 && dirty == "" {
				continue
			}
			s.Paths = append(s.Paths, pattern)
			s.Commits += n
			s.Uncommitted = s.Uncommitted || dirty != ""
		}
		if len(s.Paths) > 0 {
			stale = append(stale, s)
		}
	}
	return stale, nil
}

// Check is the docs.stale line. It is advice: a stale document never changes doctor's
// exit code, and anything that keeps the comparison from being made is "not checked".
func Check(p *project.Project) doctor.Check {
	owners := p.Config.DocOwners
	if len(owners) == 0 {
		return doctor.New(Component, doctor.NotChecked, "orai.toml has no [docs.owners]",
			"to be told when code changes and the documents that describe it do not, map paths to documents under [docs.owners] in orai.toml (`orai setup --help`)")
	}
	stale, err := Find(p.Root, owners)
	if err != nil {
		return doctor.New(Component, doctor.NotChecked, "cannot compare: "+err.Error(), "")
	}
	if len(stale) == 0 {
		return doctor.New(Component, doctor.Healthy, "owned documents changed after their paths", "").
			WithDetail(map[string]any{"stale": []Stale{}})
	}
	var names, steps []string
	for _, s := range stale {
		names = append(names, s.Doc)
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
		steps = append(steps, fmt.Sprintf("%s (%s changed since: %s)", s.Doc, strings.Join(s.Paths, ", "), strings.Join(why, " and ")))
	}
	return doctor.New(Component, doctor.Healthy,
		fmt.Sprintf("%d documents may be out of date: %s", len(stale), strings.Join(names, ", ")),
		"check and update, or leave as they are if still right: "+strings.Join(steps, "; ")).
		WithDetail(map[string]any{"stale": stale})
}
