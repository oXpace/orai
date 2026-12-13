package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/version"
)

// UpgradeNote is what a person must do after moving to Version that setup can neither
// detect nor do itself (what it can detect is internal/migrate's).
type UpgradeNote struct{ Version, Text string }

// UpgradeNotes is the list setup shows for the versions between the last setup here and
// the running one. docs/operations.md keeps the full table per version.
var UpgradeNotes = []UpgradeNote{
	{"0.13.0", "Orai follows the latest release now: `mise use github:oXpace/orai` turns a pinned version into latest, and `orai upgrade` moves it on"},
	{"0.13.0", "Role guides are the project's now: setup took the Orai block out of them; commit the guides and the new skill files"},
	{"0.13.0", "Reopen running role sessions to get the new skill, the role facts in the session prompt and the role's mise environment"},
}

var release = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

func older(a, b string) bool {
	ma, mb := release.FindStringSubmatch(a), release.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(ma[i])
		y, _ := strconv.Atoi(mb[i])
		if x != y {
			return x < y
		}
	}
	return false
}

// pendingNotes are the notes for versions after the one that last set this project up
// (none for a first setup or a development build), and records the running version.
func pendingNotes(p *project.Project) []string {
	running := version.String()
	if !release.MatchString(running) {
		return nil
	}
	path := filepath.Join(p.StateDir(), "setup-version.json")
	var last struct {
		Version string `json:"version"`
	}
	data, err := os.ReadFile(path)
	first := err != nil
	if !first {
		_ = json.Unmarshal(data, &last)
	}
	_ = state.WriteJSON(path, map[string]string{"version": running})
	if first {
		// No record: setups before 0.13.0 kept none. initialized_by tells the version.
		if v, _ := state.ReadJSON(filepath.Join(p.StateDir(), "project.json")); v != nil {
			last.Version, _ = v["initialized_by"].(string)
		}
		if last.Version == running || last.Version == "" {
			return nil
		}
	}
	var out []string
	for _, n := range UpgradeNotes {
		if older(last.Version, n.Version) && !older(running, n.Version) {
			out = append(out, "since "+last.Version+": "+n.Text)
		}
	}
	return out
}
