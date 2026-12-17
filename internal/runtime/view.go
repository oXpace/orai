package runtime

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	oraiwork "github.com/oXpace/orai/internal/work"
)

// What a person reads: a short summary when a run starts and ends, and a table for the
// state of one role. A provider's screen covers the summary while it runs, so anything
// to act on is said when it ends.

const (
	styleBold    = "1"
	styleDim     = "2"
	styleWarning = "33"
)

var providerTitles = map[string]string{"codex": "Codex", "claude": "Claude"}

var terminal = func(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type view struct {
	out          io.Writer
	color, quiet bool
}

func newView(out io.Writer, quiet bool) view {
	color := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && terminal(out)
	return view{out: out, color: color, quiet: quiet}
}

func (v view) paint(style, text string) string {
	if !v.color {
		return text
	}
	return "\x1b[" + style + "m" + text + "\x1b[0m"
}

func title(p *project.Project, role config.Role) string { return p.Name() + " › " + role.Name }

func engine(role config.Role) string {
	model := role.Model
	if model == "" {
		model = "기본 모델"
	}
	parts := []string{providerTitles[role.Provider], model}
	if role.Effort != "" {
		parts = append(parts, role.Effort)
	}
	return strings.Join(parts, " · ")
}

func folder(role config.Role) string {
	if role.Worktree == "." {
		return "프로젝트 폴더"
	}
	return role.Worktree
}

// unread never turns a failed read into "no messages".
func unread(pending *int) string {
	if pending == nil {
		return "새 메시지 확인 실패"
	}
	return fmt.Sprintf("새 메시지 %d", *pending)
}

func shortID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func (v view) started(p *project.Project, role config.Role, sessionID string, pending *int, added []string) {
	if v.quiet {
		return
	}
	talk := "새 대화"
	if sessionID != "" {
		talk = "이어서 " + shortID(sessionID)
	}
	fmt.Fprintf(v.out, "● %s  %s\n", v.paint(styleBold, title(p, role)), v.paint(styleDim, talk))
	fmt.Fprintf(v.out, "  %s\n", v.paint(styleDim, engine(role)))
	fmt.Fprintf(v.out, "  %s\n", v.paint(styleDim, folder(role)+" · "+unread(pending)))
	if len(added) > 0 {
		fmt.Fprintf(v.out, "  %s\n", v.paint(styleDim, "메일함 추가: "+strings.Join(added, ", ")))
	}
}

// nextRun is what `orai <role>` would do now.
type nextRun int

const (
	runStarts     nextRun = iota // nothing saved: a new conversation
	runResumes                   // the saved conversation
	runNeedsFresh                // refused until --fresh
	runBlocked                   // refused, and --fresh would not help
)

// judgeNextRun applies the checks Launch applies, in the same order.
func judgeNextRun(p *project.Project, role config.Role) nextRun {
	cwd, err := RoleWorktree(p, role)
	if err != nil || CheckWorktree(role, cwd) != nil {
		return runBlocked
	}
	saved, err := state.ReadJSON(p.RoleFiles(role.Name).State())
	switch {
	case err != nil:
		return runBlocked
	case saved == nil:
		return runStarts
	case ValidateSaved(saved, role, cwd) != nil:
		return runNeedsFresh
	}
	return runResumes
}

func freshAdvice(role config.Role) string {
	return "이어갈 수 없음 → orai " + role.Name + " --fresh"
}

const blockedAdvice = "다시 실행할 수 없음 → orai doctor"

// stopped reports the end of a run. Whether the conversation resumes and whether this
// run was captured are separate questions: right after /clear the identity can be
// captured while its transcript does not exist yet.
func (v view) stopped(p *project.Project, role config.Role, next nextRun, captured bool, exitCode int) {
	// Only a Codex that ended normally without capture points at hook trust. After a
	// failed exit the cause is unknown, and Claude's channel delivers without capture.
	hookSkipped := role.Provider == "codex" && !captured && exitCode == 0
	var resume, warning string
	switch next {
	case runResumes:
		resume = " · 이어가기: orai " + role.Name
		if hookSkipped {
			warning = "이번엔 알림 꺼짐 → 다음 실행에서 hook 승인"
		}
	case runNeedsFresh:
		warning = freshAdvice(role)
		if hookSkipped {
			warning += " 후 hook 승인"
		}
	default: // blocked, or the state this run wrote could not be saved
		warning = blockedAdvice
	}
	if !v.quiet {
		fmt.Fprintf(v.out, "○ %s 종료%s\n", v.paint(styleBold, title(p, role)), v.paint(styleDim, resume))
	}
	if warning != "" {
		fmt.Fprintln(v.out, v.paint(styleWarning, "! "+warning))
	}
}

// warn prints a warning line; warnings show even when quiet.
func (v view) warn(text string) {
	fmt.Fprintln(v.out, v.paint(styleWarning, "! "+text))
}

// StatusRole prints one role as a table, from the same values as the status JSON.
func StatusRole(p *project.Project, name string, out io.Writer) error {
	return statusRole(p, name, out, progressCache{}, nil, false)
}

// StatusRoles prints every role's table, as `orai status` shows them, reading each
// worktree's OpenSpec progress once.
// allChanges lists every change in the 작업 row instead of a summary.
func StatusRoles(p *project.Project, out io.Writer, allChanges ...bool) error {
	work := progressCache{}
	shared := map[string]string{} // worktree → the first role shown with it
	all := len(allChanges) > 0 && allChanges[0]
	for i, name := range p.Config.RoleNames() {
		if i > 0 {
			fmt.Fprintln(out)
		}
		if err := statusRole(p, name, out, work, shared, all); err != nil {
			return err
		}
	}
	return nil
}

// shared, when given, names the first role shown for each worktree, so roles sharing
// one list it once; all lists every change instead of a summary.
func statusRole(p *project.Project, name string, out io.Writer, work progressCache, shared map[string]string, all bool) error {
	role, err := findRole(p, name)
	if err != nil {
		return err
	}
	item := roleStatus(p, role, work)

	run, notify := "실행 중", "-"
	if item.Running && item.Suspended {
		run = "일시정지 · 그 터미널에서 fg 후 종료하거나 이어서 쓰기"
		notify = "받지 못함 (일시정지)"
	} else if item.Running {
		switch {
		case item.LastError != nil && item.deliveryOfThisRun:
			reason, _, _ := strings.Cut(fmt.Sprint(item.LastError), "\n")
			notify = "오류: " + reason
		case item.DeliveryReady:
			notify = "준비됨"
		default:
			notify = "준비 안 됨"
		}
		notify += notifyNotes(item, time.Now())
	} else {
		switch judgeNextRun(p, role) {
		case runStarts:
			run = "멈춤 · 시작: orai " + name
		case runResumes:
			run = "멈춤 · 이어가기: orai " + name
		case runNeedsFresh:
			run = "멈춤 · " + freshAdvice(role)
		default:
			run = "멈춤 · " + blockedAdvice
		}
	}
	if !item.Running && item.LastHookRun != nil {
		notify = "마지막 hook 실행 " + oraiwork.FormatAge(time.Since(*item.LastHookRun)) + " 전 (신뢰 상태: orai doctor)"
	}
	talk := "-"
	if id, _ := item.SessionID.(string); id != "" {
		talk = shortID(id)
	}

	v := newView(out, false)
	if _, err := fmt.Fprintln(out, v.paint(styleBold, title(p, role))); err != nil {
		return err
	}
	// The labels are all two Hangul syllables, so plain spaces line the values up.
	rows := [][2]string{{"상태", run}, {"실행", engine(role)}, {"대화", talk},
		{"폴더", folder(role)}, {"알림", notify}, {"메일", unread(item.Pending)}, {"미결", openLine(item)}}
	switch {
	case item.ChangesError != "":
		reason, _, _ := strings.Cut(item.ChangesError, "\n")
		rows = append(rows, [2]string{"작업", "확인 못 함 (" + reason + ")"})
	case item.Changes != nil:
		dir := worktreeKey(p, role)
		if first, seen := shared[dir]; seen && len(*item.Changes) > 0 {
			rows = append(rows, [2]string{"작업", first + " 역할과 같음"})
		} else {
			if shared != nil && len(*item.Changes) > 0 {
				shared[dir] = name
			}
			rows = append(rows, [2]string{"작업", workLine(*item.Changes, all)})
		}
	}
	if item.Guide != nil && item.Guide.Drifted() && !item.Guide.setupOnly() {
		rows = append(rows, [2]string{"지침", guideDriftText(*item.Guide) + " → orai doctor"})
	}
	if sync, ok := map[string]string{"looking": "자동 sync: 이 역할이 확인", "standing by": "자동 sync: 다른 역할이 확인",
		"off": "자동 sync 꺼짐 (orai shelf sync)"}[item.AutoSync]; ok {
		rows = append(rows, [2]string{"문서", sync})
	}
	for _, row := range rows {
		if _, err := fmt.Fprintf(out, "  %s    %s\n", v.paint(styleDim, row[0]), row[1]); err != nil {
			return err
		}
	}
	return nil
}

// openLine is the 미결 row: the received requests not closed, by kind (zero kinds left
// out), and how many are past their deadline; "-" when none, said when not counted.
func openLine(item RoleStatus) string {
	if item.OpenRequests == nil {
		reason, _, _ := strings.Cut(item.OpenRequestsError, "\n")
		return "확인 못 함 (" + reason + ")"
	}
	c := *item.OpenRequests
	var parts []string
	for _, kind := range []struct {
		label string
		n     int
	}{{"검수", c.ReviewRequest}, {"질문", c.Question}, {"작업", c.Todo}} {
		if kind.n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", kind.label, kind.n))
		}
	}
	if len(parts) == 0 {
		return "-"
	}
	line := strings.Join(parts, " · ")
	if c.Late > 0 {
		line += fmt.Sprintf(" (시한 지남 %d)", c.Late)
	}
	return line
}

// workTop is how many changes with tasks left the summary names.
const workTop = 3

// workLine is the 작업 row. The summary counts the changes in progress and the tasks
// left, then names the workTop changes with the most tasks left; all lists every change
// with its checked/total tasks (`orai status --changes`).
func workLine(changes []openspec.Change, all bool) string {
	if len(changes) == 0 {
		return "-"
	}
	if all {
		parts := make([]string, len(changes))
		for i, c := range changes {
			parts[i] = fmt.Sprintf("%s %d/%d", c.Name, c.Completed, c.Total)
		}
		return strings.Join(parts, " · ")
	}
	left := 0
	var open []openspec.Change
	for _, c := range changes {
		if n := c.Total - c.Completed; n > 0 {
			left += n
			open = append(open, c)
		}
	}
	sort.SliceStable(open, func(i, j int) bool {
		return open[i].Total-open[i].Completed > open[j].Total-open[j].Completed
	})
	line := fmt.Sprintf("변경 %d개 · 남은 과제 %d개", len(changes), left)
	if len(open) > 0 {
		names := make([]string, 0, workTop)
		for i, c := range open {
			if i == workTop {
				break
			}
			names = append(names, fmt.Sprintf("%s %d/%d", c.Name, c.Completed, c.Total))
		}
		line += " (" + strings.Join(names, " · ")
		if len(open) > workTop {
			line += fmt.Sprintf(" 외 %d개", len(open)-workTop)
		}
		line += ")"
	}
	if len(changes) > workTop || len(open) < len(changes) {
		line += " · 전체: orai status --changes"
	}
	return line
}

// worktreeKey is the role's worktree as a resolved path.
func worktreeKey(p *project.Project, role config.Role) string {
	dir := filepath.Join(p.Root, role.Worktree)
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	return dir
}

// notifyNotes adds to the 알림 row what was announced but not received, and the role's
// standby channels.
func notifyNotes(item RoleStatus, now time.Time) string {
	var notes string
	if item.NotifiedPending > 0 {
		minutes := int(now.Sub(time.Unix(int64(item.OldestNotifiedAt), 0)).Minutes())
		notes += fmt.Sprintf(" · 알렸지만 받지 않음 %d건 (가장 오래된 것 %d분 전)", item.NotifiedPending, minutes)
	}
	if c := item.TurnCut; c != nil {
		what, values := "끊김", []string{c.Source, c.Reason, c.Via}
		if c.Event == "StopFailure" {
			what, values = "실패", []string{c.Error}
		}
		var shown []string
		for _, v := range values {
			if v != "" {
				shown = append(shown, v)
			}
		}
		when := age(now.Sub(c.At)) + " 전"
		if len(shown) > 0 {
			when = strings.Join(shown, ", ") + " · " + when
		}
		notes += fmt.Sprintf(" · 마지막 턴 %s (%s)", what, when)
	}
	if len(item.StandbyChannels) > 0 {
		pids := make([]string, len(item.StandbyChannels))
		for i, pid := range item.StandbyChannels {
			pids[i] = fmt.Sprint(pid)
		}
		notes += fmt.Sprintf(" · 같은 역할의 채널 %d개 대기 (pid %s)", len(pids), strings.Join(pids, ", "))
	}
	return notes
}
