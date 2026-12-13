package runtime

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// gitIn runs git in dir and returns its trimmed output; tests replace it.
var gitIn = func(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// GuideDrift is how a role's guide in the project folder compares with the same path on
// the branch it tracks, as of the last fetch (Orai never fetches or pulls: the project
// folder is shared by the roles that run there).
type GuideDrift struct {
	// Upstream is the tracking branch compared with (e.g. origin/trunk).
	Upstream string `json:"upstream,omitempty"`
	// Behind: the upstream changed the file since the common ancestor. Local: the file in
	// the project folder differs from the common ancestor (edited, or committed and not
	// pushed).
	Behind bool `json:"behind,omitempty"`
	Local  bool `json:"local,omitempty"`
	// Uncommitted: the file differs from HEAD. Unpushed: HEAD's file differs from the
	// common ancestor (committed here, not on the upstream yet). BlockOnly: the only
	// uncommitted difference is inside the Orai block, which setup writes.
	Uncommitted bool `json:"uncommitted,omitempty"`
	Unpushed    bool `json:"unpushed,omitempty"`
	BlockOnly   bool `json:"block_only,omitempty"`
	// Unknown says why the comparison could not be made; it never reads as up to date.
	Unknown string `json:"unknown,omitempty"`
}

// Drifted reports a guide that is behind its upstream or edited here.
func (d GuideDrift) Drifted() bool { return d.Behind || d.Local }

// setupOnly reports a guide whose only change is the Orai block setup just rewrote:
// the project folder already reads it, and committing is all that is left.
func (d GuideDrift) setupOnly() bool { return !d.Behind && !d.Unpushed && d.Uncommitted && d.BlockOnly }

const (
	blockBegin = "<!-- orai:begin"
	blockEnd   = "<!-- orai:end -->"
)

// withoutBlock is text with the Orai block's lines removed.
func withoutBlock(text string) string {
	var kept []string
	in := false
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, blockBegin):
			in = true
		case strings.TrimRight(line, "\r") == blockEnd:
			in = false
		case !in:
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// guideDrift compares guide (relative to the project root) with @{u}. It compares
// against the merge base, so it can tell a guide the upstream moved past from one edited
// here; with neither it is up to date.
func guideDrift(root, guide string) GuideDrift {
	upstream, err := gitIn(root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err != nil || upstream == "" {
		if _, repo := gitIn(root, "rev-parse", "--is-inside-work-tree"); repo != nil {
			return GuideDrift{Unknown: "not a git repository"}
		}
		return GuideDrift{Unknown: "no upstream branch"}
	}
	d := GuideDrift{Upstream: upstream}
	path := "./" + strings.TrimPrefix(guide, "./")
	if _, err := gitIn(root, "ls-files", "--error-unmatch", "--", path); err != nil {
		d.Unknown = "not tracked by git"
		return d
	}
	base, err := gitIn(root, "merge-base", "HEAD", "@{u}")
	if err != nil {
		d.Unknown = "no merge base with the upstream"
		return d
	}
	baseBlob, err := gitIn(root, "rev-parse", "--verify", "--quiet", base+":"+path)
	if err != nil {
		d.Unknown = "not in the merge base"
		return d
	}
	upBlob, _ := gitIn(root, "rev-parse", "--verify", "--quiet", "@{u}:"+path) // "" when removed upstream
	workBlob, err := gitIn(root, "hash-object", "--", path)
	if err != nil {
		d.Unknown = "cannot read the file"
		return d
	}
	headBlob, _ := gitIn(root, "rev-parse", "--verify", "--quiet", "HEAD:"+path)
	d.Behind, d.Local = upBlob != baseBlob, workBlob != baseBlob
	d.Uncommitted, d.Unpushed = workBlob != headBlob, headBlob != baseBlob
	if d.Uncommitted && headBlob != "" {
		head, herr := gitIn(root, "show", "HEAD:"+path)
		work, werr := os.ReadFile(filepath.Join(root, filepath.FromSlash(guide)))
		d.BlockOnly = herr == nil && werr == nil && withoutBlock(head) == withoutBlock(strings.TrimSpace(string(work)))
	}
	return d
}

// guideDriftText is what status and doctor say about a drifted guide.
func guideDriftText(d GuideDrift) string {
	var parts []string
	if d.Behind {
		parts = append(parts, d.Upstream+"보다 뒤처짐")
	}
	if d.Uncommitted {
		parts = append(parts, "커밋하지 않은 수정이 있음")
	}
	if d.Unpushed {
		parts = append(parts, "올리지 않은 커밋이 있음")
	}
	return strings.Join(parts, " · ") + " (마지막 fetch 기준)"
}

// guideDoctorText is guideDriftText for doctor, whose messages are English.
func guideDoctorText(d GuideDrift) string {
	var parts []string
	if d.Behind {
		parts = append(parts, "behind "+d.Upstream)
	}
	if d.Uncommitted {
		parts = append(parts, "has uncommitted changes")
	}
	if d.Unpushed {
		parts = append(parts, "has commits not pushed to "+d.Upstream)
	}
	return strings.Join(parts, " and ") + " (as of the last fetch)"
}

// guideNext is the next step for a drifted guide: Orai pulls nothing itself.
func guideNext(d GuideDrift) string {
	if d.Behind {
		return "Check the roles that share the project folder, then update it there (`git pull`): the next session reads the new guide"
	}
	if d.Uncommitted {
		return "Commit the guide edits in the project folder (`git commit`) and push them so every computer shares them, or revert them"
	}
	return "Push the guide's commits (`git push`) so every computer shares them"
}

// guideCheck is doctor's view of one role's guide.
func guideCheck(p *project.Project, role config.Role) doctor.Check {
	component := "guide." + role.Name
	d := guideDrift(p.Root, role.Guide)
	detail := map[string]any{"guide": role.Guide, "upstream": d.Upstream}
	switch {
	case d.Unknown != "":
		return doctor.New(component, doctor.NotChecked, "role guide "+role.Guide+" was not compared with its upstream: "+d.Unknown, "").WithDetail(detail)
	case d.setupOnly():
		detail["uncommitted"], detail["block_only"] = true, true
		return doctor.New(component, doctor.Healthy,
			"role guide "+role.Guide+": `orai setup` updated its Orai block, not committed yet (the project folder already reads it)",
			"commit it so every computer shares it: `git commit "+role.Guide+"`").WithDetail(detail)
	case d.Drifted():
		detail["behind"], detail["local"], detail["uncommitted"], detail["unpushed"] = d.Behind, d.Local, d.Uncommitted, d.Unpushed
		text := guideDoctorText(d)
		if d.Behind {
			text = "is " + text
		}
		return doctor.New(component, doctor.Degraded, "role guide "+role.Guide+" "+text, guideNext(d)).WithDetail(detail)
	}
	return doctor.New(component, doctor.Healthy,
		fmt.Sprintf("role guide %s matches %s (as of the last fetch; orai does not fetch)", role.Guide, d.Upstream), "").WithDetail(detail)
}

// guideNote is the session context line for a drifted guide; empty otherwise, and when
// git cannot tell.
func guideNote(p *project.Project, role config.Role) string {
	if role.Guide == "" {
		return ""
	}
	d := guideDrift(p.Root, role.Guide)
	if d.Unknown != "" || !d.Drifted() || d.setupOnly() {
		return ""
	}
	return "역할 지침 " + role.Guide + ": " + guideDriftText(d) + " (이 세션은 프로젝트 폴더의 사본을 읽는다)"
}
