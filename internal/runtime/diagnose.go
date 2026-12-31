package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/mail"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
)

// hasCommit reports whether the repository at root has a first commit (a worktree
// cannot be added before one exists).
var hasCommit = func(root string) bool {
	cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", "HEAD")
	cmd.Dir = root
	return cmd.Run() == nil
}

func nextStep(p *project.Project, role config.Role) string {
	if info, err := os.Stat(filepath.Join(p.Root, role.Worktree)); err != nil || !info.IsDir() {
		if project.MainCheckout(p.Root) == "" {
			return "Create the folder " + role.Worktree
		}
		add := fmt.Sprintf("`orai setup` (adds the worktree %s on branch orai/%s)", role.Worktree, role.Name)
		if !hasCommit(p.Root) {
			return "Make the first commit (`git add -A && git commit -m \"Set up Orai\"`), then " + add
		}
		return add
	}
	return fmt.Sprintf("Fix what the reason names, or `orai run %s --fresh` for a new conversation", role.Name)
}

// notHere reports a role this computer has never run: its worktree folder does not exist
// and nothing was saved for it.
func notHere(p *project.Project, role config.Role) bool {
	if _, err := os.Stat(filepath.Join(p.Root, role.Worktree)); err == nil {
		return false
	}
	_, err := os.Stat(p.RoleFiles(role.Name).State())
	return os.IsNotExist(err)
}

// shown shortens a path under the project root to its relative form for messages.
func shown(p *project.Project, path string) string {
	if rel, err := filepath.Rel(p.Root, path); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return path
}

// Diagnose checks local state, mail and each role's resume readiness (read-only).
func Diagnose(p *project.Project) []doctor.Check {
	var checks []doctor.Check
	if moved := p.RecordedRoot(); moved != "" {
		checks = append(checks, doctor.New("project", doctor.Degraded,
			fmt.Sprintf("local state was recorded for %s (moved or copied)", moved),
			"Review .orai/, then `orai setup` to re-bind; saved sessions need --fresh").
			WithDetail(map[string]any{"root": p.Root, "id": p.ID()}))
	} else {
		// What is in effect, and where it came from: the local file's settings are listed.
		reason := project.ConfigName + " is valid"
		detail := map[string]any{"root": p.Root, "id": p.ID(), "roles": p.Config.RoleNames()}
		if p.Config.LocalFile != "" {
			reason += "; " + config.LocalName + " is applied over it"
			if keys := p.Config.LocalKeys; len(keys) > 0 {
				reason += " and sets " + strings.Join(keys, ", ")
			} else {
				reason += " and sets nothing"
			}
			detail["local"] = map[string]any{"file": p.Config.LocalFile, "keys": p.Config.LocalKeys}
		}
		checks = append(checks, doctor.New("project", doctor.Healthy, reason, "").WithDetail(detail))
	}
	if len(p.Config.Roles) == 0 {
		checks = append(checks, doctor.New("mail", doctor.NotConfigured, "no roles in orai.toml yet",
			"`orai setup --role NAME=PROVIDER` adds one (for example --role lead=codex --role dev=claude)"))
		if check, ok := leftover(p); ok {
			checks = append(checks, check)
		}
		return checks
	}
	root := mail.Root(p.MailRoot())
	switch missing := root.Missing(p.Config.Handles()); {
	case !root.Initialized():
		checks = append(checks, doctor.New("mail", doctor.NotReady, "no mailboxes yet at "+shown(p, string(root)),
			"`orai setup` or the first `orai run <role>` creates them").WithCore())
	case len(missing) > 0:
		checks = append(checks, doctor.New("mail", doctor.Degraded, "missing mailbox(es): "+strings.Join(missing, ", "),
			"The next `orai run <role>` adds them").WithCore())
	default:
		checks = append(checks, doctor.New("mail", doctor.Healthy, "mailboxes present at "+shown(p, string(root)), "").WithCore())
	}
	var guides []doctor.Check
	for _, name := range p.Config.RoleNames() {
		role := p.Config.Roles[name]
		files := p.RoleFiles(name)
		if role.Guide != "" {
			// Whether or not the role is ready to run, its next session reads this copy.
			if info, err := os.Stat(filepath.Join(p.Root, role.Guide)); err == nil && !info.IsDir() {
				guides = append(guides, guideCheck(p, role))
			}
		}
		detail := map[string]any{"provider": role.Provider, "running": state.Locked(files)}
		cwd, err := RoleWorktree(p, role)
		if err == nil {
			err = CheckWorktree(role, cwd)
		}
		var saved map[string]any
		if err == nil {
			saved, err = state.ReadJSON(files.State())
		}
		// A run whose conversation is not recorded yet has nothing to resume; deliveryCheck
		// says why once it has lasted.
		starting := err == nil && detail["running"] == true && saved != nil && saved["captured_at"] == nil
		if err == nil && !starting {
			err = ValidateSaved(saved, role, cwd)
		}
		if err != nil {
			reason := strings.ReplaceAll(err.Error(), p.Root+string(filepath.Separator), "")
			status := doctor.Degraded
			if notHere(p, role) {
				// Declared for the project but never set up here: a choice, not a fault.
				// Whoever only uses the project's tools sees no problem to fix.
				status, reason = doctor.NotConfigured, "not set up on this computer (no "+role.Worktree+" folder, no saved conversation)"
			}
			next := nextStep(p, role)
			if status == doctor.NotConfigured {
				next = "To run this role here: " + next
			}
			checks = append(checks, doctor.New("role."+name, status, reason, next).WithDetail(detail))
			continue
		}
		if role.Guide != "" {
			if info, err := os.Stat(filepath.Join(p.Root, role.Guide)); err != nil || info.IsDir() {
				checks = append(checks, doctor.New("role."+name, doctor.Degraded, "role guide is missing: "+role.Guide,
					"`orai setup` writes a starter guide (or fix `guide` under [roles."+name+"] in orai.toml)").WithDetail(detail))
				continue
			}
		}
		reason := "no saved conversation; the next run starts fresh"
		detail["session_id"] = nil
		if saved != nil {
			reason, detail["session_id"] = "exact resume ready", saved["session_id"]
		}
		if starting {
			reason = "starting; its conversation is not recorded yet"
		}
		if check, ok := deliveryCheck(p, role, detail, time.Now()); ok {
			checks = append(checks, check)
			continue
		}
		checks = append(checks, doctor.New("role."+name, doctor.Healthy, reason, "").WithDetail(detail))
	}
	checks = append(checks, guides...)
	if check, ok := hookTrustCheck(p); ok {
		checks = append(checks, check)
	}
	if check, ok := leftover(p); ok {
		checks = append(checks, check)
	}
	return checks
}

// StaleNotice is how long an announced message may stay unreceived before doctor calls
// the role degraded: the same mark AMQ's dialog hook warns at. A long turn can be
// normal, so it is not a failure.
const StaleNotice = 10 * time.Minute

// deliveryCheck reports a running role whose notifications are not landing: a standby
// channel alive beside the one that notifies, no way to notify it, or a message announced
// over StaleNotice ago and still unreceived.
func deliveryCheck(p *project.Project, role config.Role, detail map[string]any, now time.Time) (doctor.Check, bool) {
	item := SessionState(p, role)
	if !item.Running {
		return doctor.Check{}, false
	}
	name := role.Name
	if item.Suspended {
		detail["suspended"] = true
		return doctor.New("role."+name, doctor.Degraded,
			name+" is suspended (stopped with Ctrl+Z): it holds the role, but answers nothing and receives no notification",
			fmt.Sprintf("In the %s terminal, run `fg`, then go on or quit the session", name)).WithDetail(detail), true
	}
	if len(item.StandbyChannels) > 0 {
		detail["standby_channels"] = item.StandbyChannels
		return doctor.New("role."+name, doctor.Degraded,
			fmt.Sprintf("%d more Claude channel(s) of %s are standing by (pid %v); the role is open in more than one conversation, and notifications go to one of them only",
				len(item.StandbyChannels), name, item.StandbyChannels),
			fmt.Sprintf("Quit every Claude conversation of %s, then open it once with `orai %s`", name, name)).WithDetail(detail), true
	}
	if n := item.NotReady; n != nil && n.Lasting(now) {
		detail["not_ready"] = n
		reason := map[string]string{
			HookNotRun:      "its SessionStart hook has not run",
			HookRefused:     "its SessionStart hook ran and was refused",
			DeliveryFailed:  "the last notification failed",
			NotifierWaiting: "its notifier is not ready",
		}[n.Reason]
		if n.Reason == ChannelOff {
			reason = "Claude Code drops them because " + n.Detail + " is set"
		} else if n.Detail != "" {
			reason += " (" + n.Detail + ")"
		}
		return doctor.New("role."+name, doctor.Degraded,
			name+" is running but gets no notification: "+reason, notReadyAdvice(name, role.Provider, n)).WithDetail(detail), true
	}
	if item.NotifiedPending > 0 && now.Sub(time.Unix(int64(item.OldestNotifiedAt), 0)) >= StaleNotice {
		detail["notified_pending"], detail["oldest_notified_at"] = item.NotifiedPending, item.OldestNotifiedAt
		minutes := int(now.Sub(time.Unix(int64(item.OldestNotifiedAt), 0)).Minutes())
		return doctor.New("role."+name, doctor.Degraded,
			fmt.Sprintf("%d message(s) announced to %s are still unreceived (the oldest %d minutes ago); Orai sent the notification, but cannot tell whether the conversation showed it",
				item.NotifiedPending, name, minutes),
			fmt.Sprintf("In the %s terminal, check for a turn in progress or an open dialog, then `orai inbox` there", name)).WithDetail(detail), true
	}
	return doctor.Check{}, false
}
