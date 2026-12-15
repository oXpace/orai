package mail

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

// Built from pieces so the fixtures do not look like real secrets to a scanner.
func fake(prefix string, n int) string { return prefix + strings.Repeat("a1B2", n/4+1)[:n] }

func TestScanSecretsFindsEachKind(t *testing.T) {
	cases := map[string]string{
		"private key":      "-----BEGIN " + "RSA PRIVATE KEY-----",
		"api key (sk-)":    "key: " + fake("sk-"+"ant-", 40),
		"github token":     "use " + fake("gh"+"p_", 36),
		"github token pat": fake("github"+"_pat_", 60),
		"slack token":      fake("xo"+"xb-", 30),
		"aws access key":   "AK" + "IA" + "ABCDEFGHIJKLMNOP",
		"assignment":       "export DEPLOY_TOKEN=" + fake("", 20),
	}
	for name, line := range cases {
		found := ScanSecrets("first\nsecond\n" + line + "\n")
		if len(found) != 1 || found[0].Line != 3 {
			t.Errorf("%s: %q gave %+v", name, line, found)
		}
	}
}

func TestScanSecretsIgnoresOrdinaryText(t *testing.T) {
	body := strings.Join([]string{
		"GITHUB_TOKEN=$GITHUB_TOKEN",
		"API_KEY=<your key>",
		"SECRET_KEY={{ secret }}",
		"commit 48ed785e1c0b9a1f2d3c4b5a69788766554433aa",
		"id 7f3c2a10-4b8e-4c1d-9a2f-0e6d5c4b3a21",
		"the risk-free sk-learn task, ghp_ alone, AKIA alone",
		"MAX_KEYS=10",
	}, "\n")
	if found := ScanSecrets(body); len(found) != 0 {
		t.Fatalf("false alarms: %+v", found)
	}
}

func TestSendWarnsAndKeepsTheBody(t *testing.T) {
	r := newRoot(t, "lead", "dev")
	var warn bytes.Buffer
	old := SecretWarnings
	SecretWarnings = &warn
	t.Cleanup(func() { SecretWarnings = old })
	token := fake("gh"+"p_", 36)
	body := "로그\n\nGH=" + token + "\n"
	res, err := r.Send("dev", []string{"lead"}, body, SendOptions{Kind: "status"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(warn.String(), "github token (line 3)") || strings.Contains(warn.String(), token) {
		t.Fatalf("warning: %q", warn.String())
	}
	path, _, err := r.find("lead", res.ID)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), token) {
		t.Fatalf("the body must be stored as written: %v", err)
	}
}
