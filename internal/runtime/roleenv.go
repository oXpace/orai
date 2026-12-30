package runtime

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/oXpace/orai/internal/codegraph"
	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/openspec"
	"github.com/oXpace/orai/internal/project"
	"github.com/oXpace/orai/internal/roleenv"
)

// RoleIdentity is the fixed identity of the role session this process runs in, or "".
func RoleIdentity() (string, error) {
	role := os.Getenv("ORAI_ROLE")
	if role == "" {
		return "", nil
	}
	if !config.NamePattern.MatchString(role) {
		return "", errors.New("invalid ORAI_ROLE; reconnect the role")
	}
	if os.Getenv("ORAI_PROJECT") == "" || os.Getenv("ORAI_SESSION") == "" ||
		(os.Getenv("AM_ME") != "" && os.Getenv("AM_ME") != role) {
		return "", errors.New("incomplete Orai messaging environment; reconnect the role")
	}
	return role, nil
}

// foreign context inherited from another project's shell must never reach a role.
func childEnv(p *project.Project, role config.Role, nonce string) []string {
	var env []string
	spec, graph := openspec.Env(p.Config.OpenSpec), codegraph.Env(p.Config.Codegraph)
	extra := append(append([]string{}, spec...), graph...)
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "AM_") || strings.HasPrefix(kv, "AMQ_GLOBAL_ROOT=") || strings.HasPrefix(kv, "ORAI_") {
			continue
		}
		if len(spec) > 0 && strings.HasPrefix(kv, "OPENSPEC_TELEMETRY=") {
			continue
		}
		if len(graph) > 0 && strings.HasPrefix(kv, codegraph.TelemetryVar+"=") {
			continue
		}
		env = append(env, kv)
	}
	root := p.MailRoot()
	env = append(env,
		"ORAI_ROLE="+role.Name, "ORAI_RUN_NONCE="+nonce, "ORAI_STATE_DIR="+p.RolesDir(), "ORAI_PROJECT="+p.Root,
		"ORAI_SESSION="+p.Config.Session, "ORAI_MAIL_ROOT="+root,
		// The mailbox is AMQ-compatible; these let `amq` itself work inside a role session.
		"AM_ROOT="+root, "AM_BASE_ROOT="+filepath.Dir(root), "AM_ME="+role.Name, "AM_SESSION="+p.Config.Session)
	// OpenSpec's and CodeGraph's usage reporting stay off in a role session unless the
	// project turned them on.
	return append(env, extra...)
}

// sessionEnv is the whole environment of a role session, with a warning when its mise
// environment could not be read.
func sessionEnv(p *project.Project, role config.Role, cwd, nonce string) ([]string, string) {
	return roleEnv(p, role, cwd, gitNames(role.Name, cwd, childEnv(p, role, nonce)))
}

// roleEnv gives a role session its mise environment: MISE_ENV names the user's own
// environments and then the role, and the values `mise env --json` gives in the role's
// worktree are laid over env. Orai's identity variables stay as childEnv set them. A
// failure (untrusted config, mise missing) starts the role anyway with a warning.
func roleEnv(p *project.Project, role config.Role, cwd string, env []string) ([]string, string) {
	if !roleenv.Available() {
		return env, ""
	}
	caller := ""
	var out []string
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "MISE_ENV="); ok {
			caller = v
			continue
		}
		out = append(out, kv)
	}
	out = append(out, "MISE_ENV="+roleenv.MiseEnv(caller, p.Config.RoleNames(), role.Name))
	values, err := roleenv.Resolve(cwd, out)
	if err != nil {
		return out, "역할 mise 환경을 읽지 못함 → " + p.Next.Command("orai doctor") + " (" + strings.ReplaceAll(err.Error(), "\n", " ") + ")"
	}
	return roleenv.Merge(out, values), ""
}

// claudeEnvLine is what the SessionStart hook adds to CLAUDE_ENV_FILE: Claude Code
// sources it before each Bash command, so the role's mise environment follows `cd` as it
// does in a person's shell (the line mise documents for Claude Code).
const claudeEnvLine = `eval "$(mise hook-env -s bash)"`

// writeClaudeEnv adds claudeEnvLine to the file Claude Code names, once.
func writeClaudeEnv(path string) {
	if path == "" || !roleenv.Available() {
		return
	}
	if data, err := os.ReadFile(path); err == nil && strings.Contains(string(data), claudeEnvLine) {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, claudeEnvLine)
}
