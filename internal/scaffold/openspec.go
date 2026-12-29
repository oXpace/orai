package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
)

// OpenSpecConfig is OpenSpec's project configuration, which setup writes once with
// starter rules when the project declares OpenSpec.
const OpenSpecConfig = config.OpenSpecDir + "/config.yaml"

// ownLifecycle reports a top-level `lifecycle:` key outside the Orai block: OpenSpec
// reads one only, so Orai must not add a second.
func ownLifecycle(text string) bool {
	var outside []string
	in := false
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	for _, line := range strings.Split(text, "\n") {
		switch {
		case strings.HasPrefix(line, begin):
			in = true
		case strings.TrimRight(line, "\r") == Markers["hash"].End:
			in = false
		case !in:
			outside = append(outside, line)
		}
	}
	return regexp.MustCompile(`(?m)^lifecycle\s*:`).MatchString(strings.Join(outside, "\n"))
}

// topLevelKey matches a YAML line that starts a top-level setting.
var topLevelKey = regexp.MustCompile(`^([^\s#-][^:]*):(\s|$)`)

// FreeOpenSpecKeys moves the top-level settings that are not Orai's out of the Orai
// block, to just after it. OpenSpec adds a setting (skillsScope, githubCopilot) after
// the file's last one, which is the block's lifecycle, so it lands inside the block and
// rewriting or removing the block would drop it. Behind the block, the next setting
// OpenSpec adds lands outside.
func FreeOpenSpecKeys(text string) string {
	begin := strings.SplitN(Markers["hash"].Begin, " (", 2)[0]
	lines := splitLinesKeepEnds(text)
	start, end := -1, -1
	for i, line := range lines {
		if start < 0 && strings.HasPrefix(line, begin) {
			start = i
		}
		if start >= 0 && strings.TrimRight(line, "\r\n") == Markers["hash"].End {
			end = i
			break
		}
	}
	if end < 0 {
		return text
	}
	// pending holds comments and blank lines until the line after them says whose they are.
	var ours, theirs, pending []string
	side := &ours
	for _, line := range lines[start+1 : end] {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			pending = append(pending, line)
			continue
		}
		if m := topLevelKey.FindStringSubmatch(line); m != nil {
			side = &theirs
			if strings.Trim(strings.TrimSpace(m[1]), `"'`) == "lifecycle" {
				side = &ours
			}
		}
		*side = append(append(*side, pending...), line)
		pending = nil
	}
	if len(theirs) == 0 {
		return text
	}
	*side = append(*side, pending...)
	return strings.Join(lines[:start+1], "") + strings.Join(ours, "") + lines[end] +
		"\n" + strings.Trim(strings.Join(theirs, ""), "\r\n") + "\n" + strings.Join(lines[end+1:], "")
}

// LifecycleActions are the actions of the Orai block, read from its template.
func LifecycleActions() []openspec.Action {
	text := map[string]string{}
	var actions []openspec.Action
	id, in := "", false
	for _, line := range strings.Split(Template("openspec-lifecycle.yaml"), "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		key, value, _ := strings.Cut(strings.TrimPrefix(strings.TrimSpace(line), "- "), ":")
		value = strings.TrimSpace(value)
		if in = in && indent >= 8; in {
			text[id] = strings.TrimPrefix(text[id]+"\n"+line[8:], "\n")
			continue
		}
		switch key {
		case "instructions":
			in = true
		case "on":
			actions = append(actions, openspec.Action{Hook: value})
		case "action":
			actions[len(actions)-1].ID, actions[len(actions)-1].Instructions = value, text[value]
		case "mode":
			actions[len(actions)-1].Mode = value
		default:
			if indent == 4 && value == "" {
				id = key
			}
		}
	}
	return actions
}

func isOurs(a openspec.Action) bool {
	return slices.ContainsFunc(LifecycleActions(), func(o openspec.Action) bool { return o.ID == a.ID })
}

// overlapsOurs reports a preset whose issues name an Orai action. OpenSpec lists no
// actions for such a preset, only "The action 'orai-docs' is in both <a> and <b>."
func overlapsOurs(p openspec.Preset) bool {
	return slices.ContainsFunc(LifecycleActions(), func(o openspec.Action) bool {
		return strings.Contains(strings.Join(p.Issues, "\n"), "'"+o.ID+"'")
	})
}

// presetsGiving names the linked presets that give an Orai action. known is false when
// none does but the problem of one hides what it has.
func presetsGiving(l openspec.Lifecycle) (names []string, known bool) {
	known = true
	for _, p := range l.Presets {
		switch {
		case slices.ContainsFunc(p.Actions, isOurs) || overlapsOurs(p):
			names = append(names, p.Name)
		case len(p.Issues) > 0 && !slices.ContainsFunc(l.Project, isOurs):
			known = false
		}
	}
	return names, known || len(names) > 0
}

// presetGives reports whether a linked preset gives an Orai lifecycle action already:
// `openspec preset extract` moves the block's actions there. With an action in both,
// OpenSpec reads no action at all for the preset's changes, so the block has to go. Plan
// decides this for setup and doctor alike; an error is "unknown", which changes nothing.
func presetGives(root string, cfg *config.OpenSpec) (bool, error) {
	if !openspec.LinksPresets(root) {
		return false, nil
	}
	l, err := openspec.ReadLifecycle(cfg, root)
	if err != nil {
		return false, err
	}
	names, known := presetsGiving(l)
	if !known {
		return false, errors.New("a preset's lifecycle has a problem; `orai doctor` shows it")
	}
	return len(names) > 0, nil
}

var changePreset = regexp.MustCompile(`(?m)^preset\s*:\s*["']?([^\s"'#]+)`)

// changesWithout lists the active changes that use none of presets.
func changesWithout(root string, presets []string) []string {
	dir := filepath.Join(root, filepath.FromSlash(openspec.Changes))
	entries, _ := os.ReadDir(dir)
	var without []string
	for _, e := range entries {
		if !e.IsDir() || e.Name() == "archive" || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		data, _ := os.ReadFile(filepath.Join(dir, e.Name(), ".openspec.yaml"))
		if m := changePreset.FindSubmatch(data); m == nil || !slices.Contains(presets, string(m[1])) {
			without = append(without, e.Name())
		}
	}
	return without
}

// LifecycleChecks reports, for a project whose OpenSpec config links presets, whether the
// presets can be read and Orai's lifecycle actions reach every change. OpenSpec itself
// exits 0 when they do not.
func LifecycleChecks(p *project.Project) []doctor.Check {
	if p.Config.OpenSpec == nil || !openspec.LinksPresets(p.Root) {
		return nil
	}
	check := func(status, reason, next string) []doctor.Check {
		return []doctor.Check{doctor.New(openspec.Component+".lifecycle", status, reason, next)}
	}
	l, err := openspec.ReadLifecycle(p.Config.OpenSpec, p.Root)
	var problem *openspec.Problem
	switch {
	case errors.As(err, &problem):
		return check(doctor.Degraded, "OpenSpec cannot read the linked presets: "+problem.Message, problem.Fix)
	case errors.Is(err, openspec.ErrNoPresets):
		return check(doctor.NotChecked, "openspec/config.yaml links presets, but "+err.Error(), "`orai upgrade --tools`")
	case err != nil:
		return check(doctor.NotChecked, err.Error(), "")
	}
	for _, preset := range l.Presets {
		if len(preset.Issues) == 0 {
			continue
		}
		next := preset.Fix
		data, _ := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(OpenSpecConfig)))
		if overlapsOurs(preset) && hasBlock(string(data), "hash") && !ownLifecycle(string(data)) {
			next = "`orai setup` (takes the Orai block out of " + OpenSpecConfig + ")"
		}
		return check(doctor.Degraded, "changes with the preset "+preset.Name+" get no lifecycle action: "+strings.Join(preset.Issues, " "), next)
	}
	names, _ := presetsGiving(l)
	if len(names) == 0 {
		return check(doctor.Healthy, "the linked presets can be read and give none of Orai's lifecycle actions", "")
	}
	for _, preset := range l.Presets {
		var old []string
		for _, ours := range LifecycleActions() {
			if !slices.Contains(preset.Actions, ours) {
				old = append(old, ours.ID)
			}
		}
		if slices.Contains(names, preset.Name) && len(old) > 0 {
			return check(doctor.Degraded, "the preset "+preset.Name+" lacks this version's "+strings.Join(old, ", "),
				"copy the actions docs/operations.md (OpenSpec) shows into the preset, then `openspec preset update` if it is linked from a repository")
		}
	}
	if !slices.ContainsFunc(l.Project, isOurs) {
		if without := changesWithout(p.Root, names); len(without) > 0 {
			return check(doctor.Degraded, "Orai's lifecycle actions come from the preset "+strings.Join(names, ", ")+", which these changes do not use: "+strings.Join(without, ", "),
				"put `preset: "+names[0]+"` in place of `schema:` in the change's .openspec.yaml, or finish the change without the actions")
		}
	}
	return check(doctor.Healthy, "Orai's lifecycle actions come from the preset "+strings.Join(names, ", "), "")
}
