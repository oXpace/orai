package openspec

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/oXpace/orai/internal/config"
)

// Action is a lifecycle action on one hook, as OpenSpec lists it.
type Action struct{ Hook, ID, Mode, Instructions string }

// Preset is a linked preset that has lifecycle actions. When OpenSpec cannot use them
// (its lifecycle is invalid, or an action is in the project too) Issues and Fix say why
// and Actions is empty: changes with the preset then get no lifecycle action at all.
type Preset struct {
	Name    string
	Actions []Action
	Issues  []string
	Fix     string
}

// Lifecycle is what `openspec lifecycle actions --json` reports.
type Lifecycle struct {
	Project []Action
	Presets []Preset
}

// Problem is an error OpenSpec reports about the project, with the fix it gives.
type Problem struct{ Message, Fix string }

func (p *Problem) Error() string { return p.Message }

// ErrNoPresets is an OpenSpec that does not know presets (before 2.4.0).
var ErrNoPresets = errors.New("this OpenSpec does not read presets")

// presetsKey is a top-level `presets:` with an item, on the next lines or in brackets.
// OpenSpec treats an empty one as none and then lists no presets.
var presetsKey = regexp.MustCompile(`(?m)^presets[ \t]*:[ \t]*(?:\[\s*[^\]\s]|(?:#.*)?\r?\n(?:[ \t]*(?:#.*)?\r?\n)*[ \t]*-[ \t])`)

// LinksPresets reports a project whose OpenSpec config links presets.
func LinksPresets(root string) bool { return presetsKey.Match(readConfig(root)) }

// ReadLifecycle asks OpenSpec for the lifecycle actions of the project and its presets.
// It exits 0 even when a preset's actions cannot be used.
func ReadLifecycle(cfg *config.OpenSpec, root string) (Lifecycle, error) {
	var l Lifecycle
	binary, err := lookPath("openspec")
	if err != nil {
		return l, fmt.Errorf("openspec is not on PATH")
	}
	out, runErr := run([]string{binary, "lifecycle", "actions", "--json"}, root, Env(cfg), 10*time.Second)
	type hooks []struct {
		Hook    string
		Actions []struct{ ID, Mode, Instructions string }
	}
	var report struct {
		Hooks   hooks
		Presets *[]struct {
			Name  string
			Hooks hooks
			Error *struct {
				Message string
				Issues  []string
				Fix     string
			}
		}
		Status []Problem
	}
	if err := json.Unmarshal(out, &report); err != nil {
		if runErr == nil {
			runErr = err
		}
		return l, fmt.Errorf("unreadable openspec lifecycle output: %v", runErr)
	}
	if len(report.Status) > 0 {
		return l, &report.Status[0]
	}
	if runErr != nil {
		return l, runErr
	}
	if report.Presets == nil {
		return l, ErrNoPresets
	}
	flat := func(hs hooks) (all []Action) {
		for _, h := range hs {
			for _, a := range h.Actions {
				all = append(all, Action{h.Hook, a.ID, a.Mode, a.Instructions})
			}
		}
		return all
	}
	l.Project = flat(report.Hooks)
	for _, p := range *report.Presets {
		preset := Preset{Name: p.Name, Actions: flat(p.Hooks)}
		if p.Error != nil {
			preset.Issues, preset.Fix = p.Error.Issues, p.Error.Fix
			if len(preset.Issues) == 0 {
				preset.Issues = []string{p.Error.Message}
			}
		}
		l.Presets = append(l.Presets, preset)
	}
	return l, nil
}
