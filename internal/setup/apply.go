package setup

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/backup"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/style"
)

// Applicable is one item `orai setup --apply` can take: a leftover with an Apply, or one
// overlap item to remove. User items affect every project.
type Applicable struct {
	ID, Plan string
	User     bool
	leftover *Leftover
	overlap  *scaffold.Overlap
	item     string
}

// Applicables lists what --apply can take in root, and the leftovers that need the
// interactive setup (they ask a question) or can only be explained.
func Applicables(root string, leftovers []Leftover) (items []Applicable, interactive []string) {
	for i := range leftovers {
		l := &leftovers[i]
		switch {
		case l.Apply != nil:
			items = append(items, Applicable{ID: l.ID, Plan: l.Plan, leftover: l})
		case l.Choose != nil:
			interactive = append(interactive, l.ID)
		}
	}
	for _, o := range scaffold.FindOverlaps(root) {
		o := o
		list := []string{o.Path}
		if o.Kind == scaffold.OverlapSkills {
			list = o.Items
		}
		for _, item := range list {
			items = append(items, Applicable{ID: scaffold.OverlapID(root, item), Plan: "move it into the backup: " + o.What,
				User: o.User, overlap: &o, item: item})
		}
	}
	return items, interactive
}

// ApplyIDs applies exactly the items named by ids, non-interactively, keeping the
// originals in one backup run (`orai setup --restore` undoes it). Items in the user's
// folders need userScope. With dryRun it only shows what would be done. Nothing is
// applied when an ID is unknown, needs the interactive setup, or needs userScope.
func ApplyIDs(root, version string, ids []string, leftovers []Leftover, dryRun, userScope bool, next project.Next, out io.Writer) (int, error) {
	items, interactive := Applicables(root, leftovers)
	byID := map[string]Applicable{}
	var known []string
	for _, a := range items {
		byID[a.ID] = a
		known = append(known, a.ID)
	}
	sort.Strings(known)
	var chosen []Applicable
	seen := map[string]bool{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		a, ok := byID[id]
		switch {
		case !ok && contains(interactive, id):
			return 2, fmt.Errorf("%s needs an answer: run `%s` in a terminal for it", id, next.Command("orai setup"))
		case !ok:
			return 2, fmt.Errorf("nothing to apply as %q here (applicable now: %s)", id, orNone(strings.Join(known, ", ")))
		case a.User && !userScope:
			return 2, fmt.Errorf("%s is in your own folders and affects every project: add --user-scope if that is meant", id)
		}
		chosen = append(chosen, a)
	}
	if len(chosen) == 0 {
		return 2, fmt.Errorf("--apply needs IDs (applicable now: %s)", orNone(strings.Join(known, ", ")))
	}
	if dryRun {
		for _, a := range chosen {
			fmt.Fprintf(out, "would apply %s: %s\n", a.ID, a.Plan)
		}
		fmt.Fprintln(out, "nothing changed (run again without --dry-run)")
		return 0, nil
	}
	run := backup.New(root, version)
	failed := false
	for _, a := range chosen {
		var err error
		if a.leftover != nil {
			err = applyLeftover(run, *a.leftover)
		} else {
			err = removeOverlap(run, a.item, *a.overlap)
		}
		if err != nil {
			mark(out, "✗", style.Red, a.ID+": "+err.Error())
			failed = true
			continue
		}
		mark(out, "✓", style.Green, "Applied: "+a.ID)
	}
	if err := run.Close(); err != nil {
		return 1, err
	}
	if run.Stamp != "" {
		fmt.Fprintf(out, "Originals are in .orai/backups/%s: `%s` undoes this run.\n", run.Stamp, next.Command("orai setup --restore "+run.Stamp))
	}
	if failed {
		return 1, nil
	}
	return 0, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
