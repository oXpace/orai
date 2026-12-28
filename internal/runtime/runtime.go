// Package runtime owns the role session lifecycle: launch, exact resume, identity
// capture, notification and status. Orai owns the mailbox; providers own conversations.
// Orai only records which exact conversation belongs to which role and keeps one live
// process per role.
package runtime

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/project"
)

// MCPServers returns the per-process MCP entries for a role (wired to the shelf and the
// code graph by the CLI).
var MCPServers = func(*project.Project, config.Role) map[string]map[string]any { return map[string]map[string]any{} }

// Background runs beside a role session until ctx ends (wired by the CLI to keep the
// shelf index in step with the documents). It must not write to the terminal.
var Background = func(context.Context, *project.Project, config.Role) {}

// AutoSyncRole says how a role's host takes part in keeping the shelf index in step
// ("looking", "standing by", "off", or "" where it does not apply); wired by the CLI.
var AutoSyncRole = func(p *project.Project, role string, running bool) string { return "" }

// Executable is the running orai binary, used for hooks and the Claude channel.
var Executable = func() string {
	exe, err := os.Executable()
	if err != nil {
		return "orai"
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved
	}
	return exe
}

type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

func NewUUID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CanonicalUUID validates and normalizes a UUID string.
func CanonicalUUID(s string) (string, error) {
	hex := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", "")
	hex = strings.TrimPrefix(strings.TrimSuffix(strings.TrimPrefix(hex, "urn:uuid:"), "}"), "{")
	if len(hex) != 32 {
		return "", fmt.Errorf("badly formed UUID %q", s)
	}
	for _, c := range hex {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return "", fmt.Errorf("badly formed UUID %q", s)
		}
	}
	return hex[0:8] + "-" + hex[8:12] + "-" + hex[12:16] + "-" + hex[16:20] + "-" + hex[20:32], nil
}

// Now is the clock of the session contexts; tests replace it.
var Now = time.Now

// ShellQuote quotes a word for POSIX shells (hook commands run through a shell).
func ShellQuote(word string) string {
	if word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789@%+=:,./-_") == "" {
		return word
	}
	return "'" + strings.ReplaceAll(word, "'", `'"'"'`) + "'"
}

func str(m map[string]any, key string) string {
	value, _ := m[key].(string)
	return value
}

func findRole(p *project.Project, name string) (config.Role, error) {
	if role, ok := p.Config.Roles[name]; ok {
		return role, nil
	}
	known := strings.Join(p.Config.RoleNames(), ", ")
	if known == "" {
		known = "none"
	}
	return config.Role{}, &UsageError{fmt.Sprintf("unknown role %q (configured: %s)", name, known)}
}
