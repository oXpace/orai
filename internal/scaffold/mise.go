package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// InstallSpec is how a project pins Orai: a mise github-backend source until a release
// binary ships under a shorter identifier.
const InstallSpec = "github:oXpace/orai"

// miseFiles are the mise config files checked for an Orai pin, in lookup order.
var miseFiles = []string{"mise.toml", ".mise.toml", "mise.local.toml"}

// MiseFiles are the mise config files a project may have, in lookup order.
func MiseFiles() []string { return append([]string(nil), miseFiles...) }

// OraiPin reports the Orai version the project's mise files pin ("" with pinned false
// when none does), and whether root is Orai's own source checkout (never pinned).
func OraiPin(root string) (version string, pinned, source bool) {
	if isOraiSource(root) {
		return "", false, true
	}
	for _, name := range miseFiles {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			continue
		}
		var doc map[string]any
		if toml.Unmarshal(data, &doc) != nil {
			continue
		}
		tools, _ := doc["tools"].(map[string]any)
		for key, value := range tools {
			if strings.HasPrefix(key, "github:") && strings.HasSuffix(strings.TrimRight(key, "/"), "/orai") {
				switch v := value.(type) {
				case string:
					return v, true, false
				case map[string]any:
					text, _ := v["version"].(string)
					return text, true, false
				}
				return "", true, false
			}
		}
	}
	return "", false, false
}

// isOraiSource reports whether root is the Orai source checkout itself (its own module
// path is github.com/oXpace/orai), in which case it runs its own code and the "pin
// Orai" note does not apply.
func isOraiSource(root string) bool {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module")) == "github.com/oXpace/orai"
		}
	}
	return false
}

// misePinNote reports whether root pins Orai in a mise config; empty when it does (or
// when root does not need to, being the Orai source itself).
func misePinNote(root string) string {
	if isOraiSource(root) {
		return ""
	}
	for _, name := range miseFiles {
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var doc map[string]any
		if err := toml.Unmarshal(data, &doc); err != nil {
			return fmt.Sprintf("%s is not valid TOML; cannot check the Orai pin", name)
		}
		tools, _ := doc["tools"].(map[string]any)
		for key := range tools {
			if !strings.HasPrefix(key, "github:") {
				continue
			}
			if strings.HasSuffix(strings.TrimRight(key, "/"), "/orai") {
				return ""
			}
		}
	}
	return fmt.Sprintf("This project's mise.toml does not list Orai. Add it with `mise use %s` (latest; `orai upgrade` moves it on)", InstallSpec)
}
