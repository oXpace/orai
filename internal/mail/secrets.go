package mail

import (
	"fmt"
	"io"
	"regexp"
	"strings"
)

// SecretWarnings receives one line when a body about to be sent looks like it holds a
// secret (AMQ v0.266.0). nil keeps quiet; the CLI points it at stderr. The body is sent
// as written either way.
var SecretWarnings io.Writer

// Secret is one pattern hit: its kind and 1-based line, never the value.
type Secret struct {
	Kind string
	Line int
}

var secretPatterns = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"private key", regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)},
	{"api key (sk-)", regexp.MustCompile(`\bsk-[A-Za-z0-9_-]{20,}`)},
	{"github token", regexp.MustCompile(`\b(gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{40,})`)},
	{"slack token", regexp.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`)},
	{"aws access key", regexp.MustCompile(`\b(AKIA|ASIA)[0-9A-Z]{16}\b`)},
	// A variable named like a secret given a literal value: not $VAR, <placeholder>,
	// {{ template }} or ***.
	{"assignment", regexp.MustCompile(`\b[A-Z0-9_]*(TOKEN|SECRET|_KEY|PASSWORD)\s*[=:]\s*["']?[^\s"'$<{*][^\s"']{7,}`)},
}

// ScanSecrets finds secret-looking text in body, one hit per kind and line.
func ScanSecrets(body string) []Secret {
	var found []Secret
	for i, line := range strings.Split(body, "\n") {
		for _, p := range secretPatterns {
			if p.re.MatchString(line) {
				found = append(found, Secret{Kind: p.kind, Line: i + 1})
			}
		}
	}
	return found
}

func warnSecrets(body string) {
	if SecretWarnings == nil {
		return
	}
	found := ScanSecrets(body)
	if len(found) == 0 {
		return
	}
	parts := make([]string, len(found))
	for i, s := range found {
		parts[i] = fmt.Sprintf("%s (line %d)", s.Kind, s.Line)
	}
	fmt.Fprintf(SecretWarnings, "orai: warning: the message body may hold a secret: %s; the body is sent unchanged\n", strings.Join(parts, ", "))
}
