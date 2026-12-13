// Package roleenv gives each role its own mise environment (role-mise-environment).
//
// A role is a mise config environment named after the role: the team's values live in
// the committed mise.<role>.toml ([env], [tools], [tasks]) and this computer's in
// mise.<role>.local.toml, both edited with mise itself (`mise set --env <role>`). Orai
// owns one file only, .miserc.local.toml in the role's own worktree, which selects the
// environment there for every shell, `mise run` (so `orai job`) and hook-env. A role
// session gets MISE_ENV rewritten and the values of `mise env --json` from its worktree;
// Orai's own identity variables are set after them.
package roleenv

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"github.com/oXpace/orai/internal/doctor"
	"github.com/oXpace/orai/internal/project"
)

// Miserc is the file in a role's own worktree that selects its environment.
const Miserc = ".miserc.local.toml"

// File is the committed mise environment file of role.
func File(role string) string { return "mise." + role + ".toml" }

// LocalFile is this computer's mise environment file of role.
func LocalFile(role string) string { return "mise." + role + ".local.toml" }

// Stub is what setup writes into a new File: a pointer at how to fill it.
func Stub(role string) string {
	return fmt.Sprintf("# 역할 %s의 mise 환경. 이 역할의 worktree와 역할 세션에서만 적용된다.\n"+
		"# 고치는 법: mise set --env %s KEY=VALUE, mise use --env %s <도구>. 이 컴퓨터만의 값은 %s\n", role, role, role, LocalFile(role))
}

// MisercEnv reads the env list of a .miserc.local.toml ("" or unreadable: none).
func MisercEnv(data []byte) []string {
	var doc struct {
		Env []string `toml:"env"`
	}
	if toml.Unmarshal(data, &doc) != nil {
		return nil
	}
	return doc.Env
}

// MisercText is the .miserc.local.toml selecting role, keeping environments the user
// listed before it (minus other roles') in front: the role's values win.
func MisercText(existing []string, roles []string, role string) string {
	list := Selection(existing, roles, role)
	quoted := make([]string, len(list))
	for i, name := range list {
		quoted[i] = fmt.Sprintf("%q", name)
	}
	return "# orai:generated — `orai setup`이 관리한다. 이 worktree에서 역할 " + role + "의 mise 환경을 고른다.\n" +
		"env = [" + strings.Join(quoted, ", ") + "]\n"
}

// Selection is the environment list a role uses: the user's own environments in their
// order without any role's name, then the role.
func Selection(user []string, roles []string, role string) []string {
	isRole := map[string]bool{}
	for _, name := range roles {
		isRole[name] = true
	}
	var out []string
	for _, name := range user {
		name = strings.TrimSpace(name)
		if name == "" || isRole[name] || name == role {
			continue
		}
		out = append(out, name)
	}
	return append(out, role)
}

// MiseEnv is the MISE_ENV value for a role session, from the caller's MISE_ENV.
func MiseEnv(caller string, roles []string, role string) string {
	return strings.Join(Selection(strings.Split(caller, ","), roles, role), ",")
}

// Run runs mise in dir with env as the whole environment; tests replace it.
var Run = func(dir string, env []string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "mise", args...)
	cmd.Dir, cmd.Env = dir, env
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			msg := strings.TrimSpace(string(exit.Stderr))
			if i := strings.LastIndex(msg, "\n"); len(msg) > 400 && i > 0 {
				msg = msg[len(msg)-400:]
			}
			return out, fmt.Errorf("%s", msg)
		}
		return out, err
	}
	return out, nil
}

// Available reports whether mise is on PATH; tests replace it.
var Available = func() bool {
	_, err := exec.LookPath("mise")
	return err == nil
}

// Resolve is `mise env --json` in dir under env (which must carry MISE_ENV). MISE_YES
// is dropped: it would trust config files on the user's behalf.
func Resolve(dir string, env []string) (map[string]string, error) {
	var clean []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, "MISE_YES=") {
			clean = append(clean, kv)
		}
	}
	out, err := Run(dir, clean, "env", "--json")
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	if err := json.Unmarshal(out, &values); err != nil {
		return nil, fmt.Errorf("mise env --json: %v", err)
	}
	return values, nil
}

// Reserved reports a variable Orai sets for every role session (identity, mailbox):
// a role environment must not carry it, and Orai's value wins.
func Reserved(key string) bool {
	return strings.HasPrefix(key, "ORAI_") || strings.HasPrefix(key, "AM_") || strings.HasPrefix(key, "AMQ_")
}

// Merge lays the role environment's values over base (KEY=VALUE pairs), leaving out
// the reserved ones.
func Merge(base []string, values map[string]string) []string {
	if len(values) == 0 {
		return base
	}
	var out []string
	for _, kv := range base {
		key, _, _ := strings.Cut(kv, "=")
		if _, ok := values[key]; ok && !Reserved(key) {
			continue
		}
		out = append(out, kv)
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		if !Reserved(key) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		out = append(out, key+"="+values[key])
	}
	return out
}

// ReservedKeys lists the reserved variables a role environment file declares under [env].
func ReservedKeys(data []byte) []string {
	var doc struct {
		Env map[string]any `toml:"env"`
	}
	if toml.Unmarshal(data, &doc) != nil {
		return nil
	}
	var keys []string
	for key := range doc.Env {
		if Reserved(key) {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	return keys
}

// platformName matches the environment names mise uses for platforms (auto_env).
var platformName = regexp.MustCompile(`^(unix|linux|macos|windows|freebsd)(-(x64|arm64|x86|arm))?$`)

// Platform reports a role name mise also reads as a platform environment.
func Platform(role string) bool { return platformName.MatchString(role) }

// Overlaps lists files outside the role's own pair (mise.<role>.toml and .local at the
// project root) that mise also reads under the environment name role: the user's and
// the system's config.<role>.toml and mise.<role>.toml in folders above the project.
func Overlaps(projectRoot, home, role string) []string {
	var candidates []string
	if home != "" {
		dir := filepath.Join(home, ".config", "mise")
		if x := os.Getenv("MISE_CONFIG_DIR"); x != "" {
			dir = x
		}
		candidates = append(candidates, filepath.Join(dir, "config."+role+".toml"), filepath.Join(dir, "config."+role+".local.toml"))
	}
	candidates = append(candidates, filepath.Join("/etc/mise", "config."+role+".toml"))
	for dir := filepath.Dir(projectRoot); ; dir = filepath.Dir(dir) {
		for _, name := range []string{File(role), LocalFile(role), ".mise." + role + ".toml"} {
			candidates = append(candidates, filepath.Join(dir, name))
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	var found []string
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			found = append(found, path)
		}
	}
	return found
}

// Component is the doctor check of one role's environment: Component + "." + role + ".env".
func Component(role string) string { return "role." + role + ".env" }

// Check is doctor's view of each role's mise environment. Nothing without mise.
func Check(p *project.Project) []doctor.Check {
	if !Available() {
		return nil
	}
	home, _ := os.UserHomeDir()
	names := p.Config.RoleNames()
	var checks []doctor.Check
	for _, name := range names {
		role := p.Config.Roles[name]
		component := Component(name)
		own := role.Worktree != "" && role.Worktree != "."
		dir := filepath.Join(p.Root, filepath.FromSlash(role.Worktree))
		if _, err := os.Stat(dir); err != nil {
			continue // the role's own check says the worktree is missing
		}
		detail := map[string]any{"env": name, "file": File(name)}
		if data, err := os.ReadFile(filepath.Join(p.Root, File(name))); err == nil {
			if keys := ReservedKeys(data); len(keys) > 0 {
				checks = append(checks, doctor.New(component, doctor.Degraded,
					File(name)+" sets "+strings.Join(keys, ", ")+", which Orai sets for every role session (identity and mailbox); Orai's value wins",
					"remove them from "+File(name)).WithDetail(detail))
				continue
			}
		}
		if own {
			data, err := os.ReadFile(filepath.Join(dir, Miserc))
			selected := false
			for _, env := range MisercEnv(data) {
				selected = selected || env == name
			}
			if err != nil || !selected {
				checks = append(checks, doctor.New(component, doctor.Degraded,
					role.Worktree+"/"+Miserc+" does not select the environment "+name+", so shells and `orai job` there miss the role's values",
					"`orai setup`").WithDetail(detail))
				continue
			}
		}
		env := append(os.Environ(), "MISE_ENV="+MiseEnv(os.Getenv("MISE_ENV"), names, name))
		if _, err := Resolve(dir, env); err != nil {
			next := "`mise trust` in the project folder (a linked worktree shares the trust), then `orai doctor`"
			if os.Getenv("MISE_PARANOID") != "" {
				next = "`mise trust` in " + role.Worktree + " (paranoid mode trusts each file by its content)"
			}
			checks = append(checks, doctor.New(component, doctor.Degraded,
				"mise cannot read the environment "+name+" there: "+strings.ReplaceAll(err.Error(), "\n", " "), next).WithDetail(detail))
			continue
		}
		var notes []string
		if found := Overlaps(p.Root, home, name); len(found) > 0 {
			notes = append(notes, "mise also reads "+strings.Join(found, ", ")+" for the environment "+name)
		}
		if Platform(name) {
			notes = append(notes, "mise also reads platform files for "+name+" (auto_env)")
		}
		reason := "role " + name + " uses the mise environment " + name + " (" + File(name) + ")"
		if _, err := os.Stat(filepath.Join(p.Root, File(name))); err != nil {
			reason = "role " + name + " selects the mise environment " + name + "; no " + File(name) + " yet gives it values of its own"
		}
		if !own {
			reason += " in its role sessions"
		}
		c := doctor.New(component, doctor.Healthy, reason, "")
		if len(notes) > 0 {
			c = doctor.New(component, doctor.Healthy, reason+"; "+strings.Join(notes, "; "),
				"move those files, or rename the role (`orai role rename`) if they should not apply")
		}
		checks = append(checks, c.WithDetail(detail))
	}
	return checks
}

// SetupStep is setup's tool step for role environments. When mise refuses the project's
// config as untrusted, it runs `mise trust` in the project folder once (setup is the
// person preparing this project; a linked worktree shares the trust), then installs the
// tools each role's own worktree declares (`mise install`, covering mise.<role>.toml).
func SetupStep(p *project.Project) string {
	if !Available() {
		return "role environments: skipped (mise is not installed)"
	}
	trusted := ""
	if _, err := Resolve(p.Root, os.Environ()); err != nil && strings.Contains(err.Error(), "not trusted") {
		if _, terr := Run(p.Root, os.Environ(), "trust"); terr == nil {
			trusted = "trusted the project's mise config; "
		}
	}
	var done, failed []string
	for _, name := range p.Config.RoleNames() {
		role := p.Config.Roles[name]
		if role.Worktree == "" || role.Worktree == "." {
			continue
		}
		dir := filepath.Join(p.Root, filepath.FromSlash(role.Worktree))
		if _, err := os.Stat(filepath.Join(dir, Miserc)); err != nil {
			continue
		}
		env := append(os.Environ(), "MISE_ENV="+MiseEnv(os.Getenv("MISE_ENV"), p.Config.RoleNames(), name))
		var clean []string
		for _, kv := range env {
			if !strings.HasPrefix(kv, "MISE_YES=") {
				clean = append(clean, kv)
			}
		}
		if _, err := Run(dir, clean, "install"); err != nil {
			failed = append(failed, name+" ("+strings.SplitN(err.Error(), "\n", 2)[0]+")")
			continue
		}
		done = append(done, name)
	}
	switch {
	case len(failed) > 0:
		return "role environments: " + trusted + "mise install failed for " + strings.Join(failed, ", ") + " (see `orai doctor`)"
	case len(done) == 0:
		return "role environments: " + trusted + "no role has its own worktree"
	}
	return "role environments: " + trusted + "tools installed for " + strings.Join(done, ", ")
}
