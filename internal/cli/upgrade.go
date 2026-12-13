package cli

import (
	"io"

	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/runtime"
	"github.com/oXpace/orai/internal/scaffold"
	"github.com/oXpace/orai/internal/tools"
	"github.com/oXpace/orai/internal/upgrade"
)

const upgradeHelp = `usage: orai upgrade [--now] [--tools] [--check | --dry-run] [--project PATH]

Move Orai to the latest release and set the project up with it: one command for
` + "`mise upgrade github:oXpace/orai`" + `, the new orai's ` + "`orai setup`" + ` and its diagnosis.
mise.toml keeps saying latest; the release before stays installed for 24 hours, so
` + "`mise use -g github:oXpace/orai@<version>`" + ` goes back at once.

  --now                 take a release mise still holds (it waits 24 hours after a
                        release by default): --minimum-release-age 0s
  --tools               also upgrade the tools Orai uses that the global mise config
                        holds (OpenSpec, CodeGraph, QMD), then ` + "`openspec update`" + ` for
                        OpenSpec's skills. The next setup reindexes a graph CodeGraph asks for
  --check               only say whether an upgrade is available (exit 1 when one is)
  --dry-run             show what mise would upgrade; change nothing

A mise file that pins an exact Orai version is left alone (` + "`mise use github:oXpace/orai`" + `
follows the latest again). ` + "`orai doctor`" + ` (orai.version) says when a newer release is out:
it asks GitHub at most once a day, never inside a role session, and not at all with
ORAI_NO_UPDATE_CHECK set.
`

func runUpgrade(argv []string, stdout io.Writer) (int, error) {
	return withProject(argv, map[string]bool{"now": false, "tools": false, "check": false, "dry-run": false}, func(p *project.Project, o options) (int, error) {
		if len(o.args) > 0 {
			return exitUsage, usagef("upgrade takes no positional arguments")
		}
		if o.flag("check") && o.flag("dry-run") {
			return exitUsage, usagef("--check and --dry-run contradict each other")
		}
		pinned, _, _ := scaffold.OraiPin(p.Root)
		var names []string
		for _, t := range tools.Wanted(p.Config) {
			names = append(names, t.Binary)
		}
		var specs []string
		if o.flag("tools") {
			specs = upgrade.GlobalSpecs(names)
		}
		var running []string
		for _, name := range p.Config.RoleNames() {
			if runtime.Running(p, name) {
				running = append(running, name)
			}
		}
		return upgrade.Run(p, upgrade.Options{Check: o.flag("check"), Now: o.flag("now"), DryRun: o.flag("dry-run"), Tools: o.flag("tools")},
			pinned, specs, running, stdout)
	})
}
