package runtime

import (
	"os/exec"
	"strings"
)

// gitNames makes a role's commits say which role made them: the author and committer
// names get " (<role>)" after the person's own name. The email stays as it is, so the
// commits still belong to the same account. It goes under the role's mise environment,
// whose own GIT_*_NAME wins. No git or no name: nothing is set and git behaves as before.
func gitNames(role, cwd string, env []string) []string {
	for _, who := range []string{"author", "committer"} {
		key := "GIT_" + strings.ToUpper(who) + "_NAME"
		var name string
		var rest []string
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, key+"="); ok {
				name = v
				continue
			}
			rest = append(rest, kv)
		}
		for _, config := range []string{who + ".name", "user.name"} {
			if name == "" {
				name = gitConfig(cwd, env, config)
			}
		}
		if name == "" || (who == "committer" && signsByCommitterName(cwd, env)) {
			continue
		}
		env = append(rest, key+"="+name+" ("+role+")")
	}
	return env
}

// signsByCommitterName: without user.signingkey git asks GPG for the key of
// "<committer name> <email>", and a changed name finds none, so the commit would fail.
func signsByCommitterName(cwd string, env []string) bool {
	if gitConfig(cwd, env, "user.signingkey") != "" || gitConfig(cwd, env, "gpg.format") == "ssh" {
		return false
	}
	return gitConfig(cwd, env, "--type=bool", "commit.gpgsign") == "true" ||
		gitConfig(cwd, env, "--type=bool", "tag.gpgsign") == "true"
}

func gitConfig(cwd string, env []string, args ...string) string {
	cmd := exec.Command("git", append([]string{"config", "--get"}, args...)...)
	cmd.Dir, cmd.Env = cwd, env
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
