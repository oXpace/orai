package openspec

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/oXpace/orai/internal/config"
	"github.com/oXpace/orai/internal/doctor"
)

// defaultSchema ships with OpenSpec, so it is not looked up.
const defaultSchema = "spec-driven"

var schemaKey = regexp.MustCompile(`(?m)^schema\s*:\s*["']?([^\s"'#]+)`)

// schemaChecks reports a config.yaml that names a schema OpenSpec cannot find and, when
// deep, whether the project's own schemas are valid. It says nothing about a project that
// uses OpenSpec's own. `openspec schema` is experimental: output Orai cannot read is
// not-checked, never a problem of the project.
func schemaChecks(binary, root string, env []string, deep bool) []doctor.Check {
	const component = Component + ".schema"
	unread := func(args string, err error) []doctor.Check {
		return []doctor.Check{doctor.New(component, doctor.NotChecked, fmt.Sprintf("`openspec schema %s` gave no report Orai can read: %v", args, err), "")}
	}
	if m := schemaKey.FindSubmatch(readConfig(root)); m != nil && string(m[1]) != defaultSchema {
		name := string(m[1])
		out, runErr := run([]string{binary, "schema", "which", name, "--json"}, root, env, 30*time.Second)
		var which struct {
			Name      string
			Available []string
		}
		if err := json.Unmarshal(out, &which); err != nil || which.Name == "" && which.Available == nil {
			if runErr == nil {
				runErr = err
			}
			return unread("which", runErr)
		}
		if which.Name == "" {
			return []doctor.Check{doctor.New(component, doctor.Degraded,
				fmt.Sprintf("openspec/config.yaml names the schema %q, which OpenSpec cannot find, so new changes fail", name),
				"set `schema:` in openspec/config.yaml to one of: "+strings.Join(which.Available, ", "))}
		}
	}
	if _, err := os.Stat(filepath.Join(root, config.OpenSpecDir, "schemas")); !deep || err != nil {
		return nil
	}
	out, runErr := run([]string{binary, "schema", "validate", "--json"}, root, env, 60*time.Second)
	var report struct {
		Schemas *[]struct {
			Name   string
			Valid  bool
			Issues []struct{ Message string }
		}
	}
	if err := json.Unmarshal(out, &report); err != nil || report.Schemas == nil {
		if runErr == nil {
			runErr = err
		}
		return unread("validate", runErr)
	}
	var failed []string
	for _, s := range *report.Schemas {
		if s.Valid {
			continue
		}
		why := ""
		if len(s.Issues) > 0 {
			why, _, _ = strings.Cut(s.Issues[0].Message, "\n")
			why = ": " + why
		}
		failed = append(failed, s.Name+why)
	}
	if len(failed) > 0 {
		return []doctor.Check{doctor.New(component, doctor.Degraded,
			fmt.Sprintf("%d of %d project schema(s) are invalid: %s", len(failed), len(*report.Schemas), strings.Join(failed, "; ")),
			"`openspec schema validate` shows what to fix in openspec/schemas")}
	}
	return []doctor.Check{doctor.New(component, doctor.Healthy, fmt.Sprintf("%d project schema(s) valid", len(*report.Schemas)), "")}
}
