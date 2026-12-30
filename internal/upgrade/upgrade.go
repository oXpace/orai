// Package upgrade keeps Orai and its tools on the latest release (upgrade-command).
//
// Versions are never pinned: mise.toml says `latest` and `mise upgrade` moves to the
// newest release mise allows. mise hides a release for 24 hours (minimum_release_age);
// `--now` takes it at once. Orai asks GitHub at most once a day whether a newer release
// exists, because `mise outdated` does not show one that is still hidden.
package upgrade

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/state"
	"github.com/oXpace/orai/internal/tools"
)

// Spec is Orai's mise spec.
const Spec = "github:oXpace/orai"

// Release is the newest published release.
type Release struct {
	Tag       string    `json:"tag_name"`
	Published time.Time `json:"published_at"`
}

// Latest asks GitHub for the newest release; tests replace it.
var Latest = func() (Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/oXpace/orai/releases/latest", nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "orai")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Release{}, fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var r Release
	err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r)
	return r, err
}

// Now is the clock; tests replace it.
var Now = time.Now

// HoldPeriod is mise's default minimum_release_age.
const HoldPeriod = 24 * time.Hour

var semver = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)

// Newer reports whether release version a is newer than b (both X.Y.Z).
func Newer(a, b string) bool {
	ma, mb := semver.FindStringSubmatch(a), semver.FindStringSubmatch(b)
	if ma == nil || mb == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(ma[i])
		y, _ := strconv.Atoi(mb[i])
		if x != y {
			return x > y
		}
	}
	return false
}

// cached is the once-a-day answer kept in .orai/update-check.json.
type cached struct {
	Checked time.Time `json:"checked"`
	Release Release   `json:"release"`
}

// Check is doctor's orai.version: whether a release newer than running is out. It asks
// at most once a day, never inside a role session, never with ORAI_NO_UPDATE_CHECK set,
// and never for a development build. A failed question is not-checked, never "current".
func Check(p *project.Project, running string) doctor.Check {
	const component = "orai.version"
	switch {
	case !semver.MatchString(running):
		return doctor.New(component, doctor.NotChecked, "development build "+running+"; no release to compare", "")
	case os.Getenv("ORAI_NO_UPDATE_CHECK") != "":
		return doctor.New(component, doctor.NotChecked, "update check off (ORAI_NO_UPDATE_CHECK)", "")
	case os.Getenv("ORAI_ROLE") != "":
		return doctor.New(component, doctor.NotChecked, "not checked inside a role session", "")
	}
	path := filepath.Join(p.StateDir(), "update-check.json")
	var c cached
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &c)
	}
	if c.Release.Tag == "" || Now().Sub(c.Checked) > 24*time.Hour {
		r, err := Latest()
		if err != nil {
			return doctor.New(component, doctor.NotChecked, "could not ask GitHub for the latest release: "+err.Error(), "")
		}
		c = cached{Checked: Now(), Release: r}
		_ = state.WriteJSON(path, c)
	}
	latest := strings.TrimPrefix(c.Release.Tag, "v")
	if !Newer(latest, running) {
		return doctor.New(component, doctor.Healthy, "orai "+running+" is the latest release", "")
	}
	next := "`orai upgrade`"
	if age := Now().Sub(c.Release.Published); age < HoldPeriod {
		next = fmt.Sprintf("`orai upgrade --now` (mise holds a release for 24 hours; plain `orai upgrade` takes it after %s)",
			c.Release.Published.Add(HoldPeriod).Local().Format("2006-01-02 15:04"))
	}
	return doctor.New(component, doctor.Healthy, "orai "+latest+" is out; this is "+running, next).
		WithDetail(map[string]any{"latest": latest, "running": running, "published": c.Release.Published})
}

// Options are `orai upgrade`'s flags.
type Options struct {
	Check, Now, DryRun, Tools bool
}

// Mise runs mise in dir, passing the terminal through; tests replace it. It returns the
// exit code (an error only when mise could not run).
var Mise = func(dir string, out io.Writer, args ...string) (int, error) {
	cmd := exec.Command("mise", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Stdin = dir, out, out, os.Stdin
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "MISE_YES=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 0, err
	}
	return 0, nil
}

// Orai runs the orai on PATH (the upgraded one) with args; tests replace it.
var Orai = func(dir string, out io.Writer, args ...string) (int, error) {
	cmd := exec.Command("orai", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr, cmd.Stdin = dir, out, out, os.Stdin
	err := cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode(), nil
	}
	return 0, err
}

// Run is `orai upgrade`: mise upgrade for Orai (and with Tools for the global tools),
// then the new orai's setup, which ends with the diagnosis. pinned is the exact version
// a mise file holds ("" or "latest" for none); toolSpecs are the specs to upgrade with Tools.
func Run(p *project.Project, o Options, pinned string, toolSpecs []string, running []string, out io.Writer) (int, error) {
	if pinned != "" && pinned != "latest" {
		fmt.Fprintf(out, "! A mise file pins Orai %s, so it is not upgraded. To follow the latest: mise use %s\n", pinned, Spec)
		if !o.Tools {
			return 1, nil
		}
	}
	specs := []string{}
	if pinned == "" || pinned == "latest" {
		specs = append(specs, Spec)
	}
	if o.Tools {
		specs = append(specs, toolSpecs...)
	}
	if len(specs) == 0 {
		fmt.Fprintln(out, "Nothing to upgrade.")
		return 0, nil
	}
	args := []string{"upgrade"}
	if o.Now {
		args = append(args, "--minimum-release-age", "0s")
	}
	switch {
	case o.Check:
		args = append(args, "--dry-run-code")
	case o.DryRun:
		args = append(args, "--dry-run")
	}
	args = append(args, specs...)
	code, err := Mise(p.Root, out, args...)
	if err != nil {
		return 1, fmt.Errorf("mise: %w (install mise: https://mise.jdx.dev)", err)
	}
	if o.Check {
		if code == 1 {
			fmt.Fprintln(out, "An upgrade is available: "+p.Next.Command("orai upgrade"))
		} else if code == 0 {
			fmt.Fprintln(out, p.Next.Guidance("Up to date (mise holds a release for 24 hours; `orai upgrade --check --now` looks past that)"))
		}
		return code, nil
	}
	if code != 0 {
		return 1, fmt.Errorf("mise %s exited with %d", strings.Join(args, " "), code)
	}
	if o.DryRun {
		fmt.Fprintln(out, "Then: "+p.Next.Command("orai setup")+" (the upgraded orai), which ends with the diagnosis.")
		return 0, nil
	}
	if o.Tools && slices.ContainsFunc(specs, tools.OpenSpec.Installs) {
		if err := UpdateOpenSpec(out); err != nil {
			fmt.Fprintf(out, "! OpenSpec's skills were not refreshed (openspec update: %v). Run it again: cd ~ && openspec update\n", err)
		}
	}
	fmt.Fprintln(out, "\nSetting the project up with the upgraded orai:")
	code, err = Orai(p.Root, out, "setup")
	if err != nil {
		return 1, err
	}
	if len(running) > 0 {
		fmt.Fprintf(out, "\nRunning roles keep the old orai until they reopen (they were told the rules changed): %s\n", strings.Join(running, ", "))
	}
	return code, nil
}

// GlobalTools lists the names in the user's global mise config, by `mise ls -g --json`;
// tests replace it.
var GlobalTools = func() ([]string, error) {
	out, err := exec.Command("mise", "ls", "-g", "--json").Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && len(exit.Stderr) > 0 {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("mise ls -g: %w", err)
	}
	var listed map[string]any
	if err := json.Unmarshal(out, &listed); err != nil {
		return nil, fmt.Errorf("mise ls -g --json: %w", err)
	}
	return slices.Sorted(maps.Keys(listed)), nil
}

// ToolSpecs picks from the global names the ones that install a wanted tool, and names
// the tools none installs.
func ToolSpecs(global []string, wanted []tools.Tool) (specs, missing []string) {
	for _, t := range wanted {
		found := false
		for _, spec := range global {
			if t.Installs(spec) {
				specs, found = append(specs, spec), true
			}
		}
		if !found {
			missing = append(missing, t.Binary)
		}
	}
	return specs, missing
}

// UpdateOpenSpec refreshes OpenSpec's skills for every project; tests replace it.
var UpdateOpenSpec = func(out io.Writer) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cmd := exec.Command("openspec", "update")
	cmd.Dir, cmd.Stdout, cmd.Stderr = home, out, out
	cmd.Env = append(os.Environ(), "OPENSPEC_TELEMETRY=0")
	return cmd.Run()
}
