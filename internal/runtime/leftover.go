package runtime

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
)

// GuideDir is where setup writes role guides; a guide there that no role names is a
// leftover of a removed or renamed role.
const GuideDir = ".agents/roles"

// leftover reports what roles no longer declared left behind: a mailbox (with how many
// messages were never received), saved state, a guide. Nothing is removed: the old
// inbox may still hold work, as Docker Compose warns about orphan containers and
// removes them only when asked. ok is false when nothing is left.
func leftover(p *project.Project) (doctor.Check, bool) {
	declared := map[string]bool{}
	for _, handle := range p.Config.Handles() {
		declared[handle] = true
	}
	guides := map[string]bool{}
	for _, role := range p.Config.Roles {
		guides[path.Clean(filepath.ToSlash(role.Guide))] = true
	}
	var parts, paths []string
	var mailboxes []string
	pending := false          // something a person may still need: unread or set-aside mail, a saved conversation
	gone := map[string]bool{} // names a removed role left a mailbox or state under
	root := mail.Root(p.MailRoot())
	if entries, err := os.ReadDir(root.Path("agents")); err == nil {
		for _, e := range entries {
			if !e.IsDir() || declared[e.Name()] {
				continue
			}
			entries, _ := os.ReadDir(root.Path("agents", e.Name(), "inbox", "new"))
			unread := 0
			for _, m := range entries {
				if m.Type().IsRegular() && strings.HasSuffix(m.Name(), ".md") {
					unread++
				}
			}
			aside, _ := os.ReadDir(root.Path("agents", e.Name(), "dlq", "new"))
			box := shown(p, root.Path("agents", e.Name(), "inbox", "new"))
			parts = append(parts, fmt.Sprintf("mailbox %s (%d unread in %s)", e.Name(), unread, box))
			paths = append(paths, shown(p, root.Path("agents", e.Name())))
			pending = pending || unread > 0 || len(aside) > 0
			mailboxes = append(mailboxes, e.Name())
			gone[e.Name()] = true
		}
	}
	if entries, err := os.ReadDir(p.RolesDir()); err == nil {
		for _, e := range entries {
			name, isState := strings.CutSuffix(e.Name(), ".json")
			if e.IsDir() || !isState || strings.Contains(name, ".") || declared[name] {
				continue
			}
			parts = append(parts, "saved conversation "+shown(p, filepath.Join(p.RolesDir(), e.Name())))
			paths = append(paths, shown(p, filepath.Join(p.RolesDir(), e.Name())))
			pending = true
			gone[name] = true
		}
	}
	if entries, err := os.ReadDir(filepath.Join(p.Root, filepath.FromSlash(GuideDir))); err == nil {
		for _, e := range entries {
			// Only a guide named after a role that left a mailbox or state: other notes
			// kept there are the project's.
			rel := GuideDir + "/" + e.Name()
			name, isGuide := strings.CutSuffix(e.Name(), ".md")
			if !e.IsDir() && isGuide && gone[name] && !guides[rel] {
				parts = append(parts, "guide "+rel)
				paths = append(paths, rel)
			}
		}
	}
	if len(parts) == 0 {
		return doctor.Check{}, false
	}
	sort.Strings(mailboxes)
	remove := "`rm -r " + strings.Join(paths, " ") + "`"
	reason := "roles no longer in orai.toml left: " + strings.Join(parts, "; ")
	if !pending {
		// Empty leftovers harm nothing: say so without failing the diagnosis.
		return doctor.New("roles.leftover", doctor.Healthy, reason+" (nothing unread)",
			"Remove them when no longer needed: "+remove).
			WithDetail(map[string]any{"mailboxes": mailboxes}), true
	}
	return doctor.New("roles.leftover", doctor.Degraded, reason,
		"Read what you still need (messages are files in the folders named), then "+remove+"; doctor never deletes them").
		WithDetail(map[string]any{"mailboxes": mailboxes}), true
}
