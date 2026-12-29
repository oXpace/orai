package cli

import (
	"fmt"
	"io"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
)

const roleHelp = `usage: orai role rename <old> <new> [--dry-run]
       orai role remove <name> [--dry-run]

Carry what a renamed or removed role left behind. Orai never edits orai.toml: rename or
remove the role there first (and end its session), then:

  rename <old> <new>    move the old name's mailbox (unread messages included), saved
                        conversation and notification state, and its guide when <new>
                        has none yet, to <new>. Messages others already sent keep the old
                        name in their headers
  remove <name>         move them into .orai/archive/<name>-<time>/; nothing is deleted
  --dry-run             print what would move and change nothing

Both record what became of the old name (.orai/renamed-roles.json): a message sent or
replied to that name is then refused with the new name or the archive, not delivered.
` + "`orai doctor`" + ` (roles.leftover) lists what removed or renamed roles left.
`

func runRoleCommand(argv []string, stdout io.Writer) (int, error) {
	return withProject(argv, map[string]bool{"dry-run": false}, func(p *project.Project, o options) (int, error) {
		switch {
		case len(o.args) == 3 && o.args[0] == "rename":
			return 0, runtime.RenameRole(p, o.args[1], o.args[2], o.flag("dry-run"), stdout)
		case len(o.args) == 2 && o.args[0] == "remove":
			return 0, runtime.RemoveRole(p, o.args[1], o.flag("dry-run"), stdout)
		case len(o.args) == 0:
			fmt.Fprint(stdout, roleHelp)
			return exitUsage, nil
		}
		return exitUsage, usagef("usage: orai role rename <old> <new> | orai role remove <name> [--dry-run]")
	})
}
