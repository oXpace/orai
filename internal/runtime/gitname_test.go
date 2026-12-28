package runtime

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oXpace/orai/internal/roleenv"
)

// gitHome points git at a global config of the test's own and an empty repository.
func gitHome(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	global := filepath.Join(dir, "gitconfig")
	if err := os.WriteFile(global, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, key := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(key, "")
		os.Unsetenv(key)
	}
	repo := filepath.Join(dir, "repo")
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	return repo
}

func names(env []string) (author, committer string) {
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "GIT_AUTHOR_NAME="); ok {
			author += v
		}
		if v, ok := strings.CutPrefix(kv, "GIT_COMMITTER_NAME="); ok {
			committer += v
		}
	}
	return author, committer
}

// 시나리오: 역할이 만든 커밋
func TestRoleCommitsCarryTheRoleNameAndTheSameEmail(t *testing.T) {
	repo := gitHome(t, "[user]\nname = Kim Min\nemail = kim@example.com\n")
	cmd := exec.Command("git", "commit", "-q", "--allow-empty", "-m", "x")
	cmd.Dir, cmd.Env = repo, gitNames("dev", repo, os.Environ())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	out, err := exec.Command("git", "-C", repo, "log", "-1", "--format=%an|%ae|%cn|%ce").Output()
	if want := "Kim Min (dev)|kim@example.com|Kim Min (dev)|kim@example.com"; err != nil || strings.TrimSpace(string(out)) != want {
		t.Fatalf("%s, want %s (%v)", out, want, err)
	}
}

func TestGitNamesFollowWhatGitWouldUse(t *testing.T) {
	const user = "[user]\nname = Kim\n"
	for name, tc := range map[string]struct {
		config, shell, author, committer string
	}{
		"no name":                       {"", "", "", ""},
		"the shell's author name":       {user, "Lee", "Lee (dev)", "Kim (dev)"},
		"author.name":                   {user + "[author]\nname = Park\n", "", "Park (dev)", "Kim (dev)"},
		"GPG key found by the name":     {user + "[commit]\ngpgsign = true\n", "", "Kim (dev)", ""},
		"GPG key found by the tag name": {user + "[tag]\ngpgsign = yes\n", "", "Kim (dev)", ""},
		"GPG key named":                 {user + "signingkey = ABC\n[commit]\ngpgsign = true\n", "", "Kim (dev)", "Kim (dev)"},
		"SSH signing":                   {user + "[commit]\ngpgsign = true\n[gpg]\nformat = ssh\n", "", "Kim (dev)", "Kim (dev)"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := gitHome(t, tc.config)
			env := os.Environ()
			if tc.shell != "" {
				env = append(env, "GIT_AUTHOR_NAME="+tc.shell)
			}
			if author, committer := names(gitNames("dev", repo, env)); author != tc.author || committer != tc.committer {
				t.Fatalf("author %q committer %q, want %q and %q", author, committer, tc.author, tc.committer)
			}
		})
	}
	t.Run("no git", func(t *testing.T) {
		repo := gitHome(t, user)
		t.Setenv("PATH", t.TempDir())
		if author, committer := names(gitNames("dev", repo, os.Environ())); author+committer != "" {
			t.Fatalf("author %q committer %q without git", author, committer)
		}
	})
}

// 시나리오: 역할 mise 환경이 정한 이름
func TestTheRoleEnvironmentsGitNameWins(t *testing.T) {
	f := newFixture(t)
	repo := gitHome(t, "[user]\nname = Kim\n")
	oldRun, oldAvail := roleenv.Run, roleenv.Available
	defer func() { roleenv.Run, roleenv.Available = oldRun, oldAvail }()
	roleenv.Available = func() bool { return true }
	roleenv.Run = func(string, []string, ...string) ([]byte, error) { return []byte(`{"GIT_AUTHOR_NAME":"Bot"}`), nil }
	env, warning := sessionEnv(f.p, f.p.Config.Roles["lead"], repo, "n1")
	if author, committer := names(env); warning != "" || author != "Bot" || committer != "Kim (lead)" {
		t.Fatalf("author %q committer %q warning %q", author, committer, warning)
	}
}
