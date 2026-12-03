package setup

import (
	"fmt"

	"github.com/oXpace/orai/internal/backup"
)

// Leftover is one trace an older Orai left that this version handles differently
// (add-setup-migrations). It is found from files and processes as they are, never from
// a record of the last version run, so any computer and any skipped versions give the
// same answer, and a settled leftover is not found again.
type Leftover struct {
	ID, Since, Summary string
	// Plan says what applying does; Apply does it, keeping originals in the run (nil:
	// the leftover is only explained). Choose, when set, asks what applying needs.
	Plan   string
	Apply  func(run *backup.Run) error
	Choose func(g *Guide) (Leftover, error)
	// Owner is the doctor check that already reports this symptom ("" when none).
	Owner string
	// Early leftovers are settled before the settings are read (schema 1).
	Early bool
}

// askLeftover asks whether to apply one leftover; one that can only be explained goes
// to the notes.
func (g *Guide) askLeftover(a *answers, l Leftover) error {
	if l.Apply == nil && l.Choose == nil {
		a.notes = append(a.notes, fmt.Sprintf("%s (since %s): %s. %s", l.ID, l.Since, l.Summary, l.Plan))
		return nil
	}
	pick, err := g.choose(fmt.Sprintf("Left from an older Orai (%s): %s\n  Applying: %s", l.Since, l.Summary, l.Plan),
		[]string{"Leave it", "Apply (originals are kept in the backup)"}, 0)
	if err != nil {
		return err
	}
	if pick == 0 {
		if l.Early {
			return ErrEarlyLeftover{l}
		}
		return nil
	}
	if l.Choose != nil {
		if l, err = l.Choose(g); err != nil {
			return err
		}
	}
	a.fixes = append(a.fixes, l)
	return nil
}

// applyLeftover applies a picked leftover. One that fails halfway is put back from the
// run's backups, so a leftover is either applied or left as it was.
func applyLeftover(run *backup.Run, l Leftover) error {
	if l.Apply == nil {
		return nil
	}
	mark := run.Mark()
	err := l.Apply(run)
	if err != nil {
		if undoErr := run.Undo(mark); undoErr != nil {
			return fmt.Errorf("%v; putting it back also failed: %v", err, undoErr)
		}
		return fmt.Errorf("%v; what it had changed was put back", err)
	}
	return nil
}

// ErrEarlyLeftover is a leftover left in place that keeps the settings from being read
// (schema 1): setup stops there, as it does without asking.
type ErrEarlyLeftover struct{ Leftover Leftover }

func (e ErrEarlyLeftover) Error() string {
	return e.Leftover.Summary + "; setup cannot go on without it (" + e.Leftover.Plan + ")"
}
