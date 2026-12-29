package config

import (
	"path"
	"sort"
	"strings"
)

func table(value any, where string, allowed ...string) (map[string]any, error) {
	t, ok := value.(map[string]any)
	if !ok {
		return nil, errorf("%s must be a table", where)
	}
	allow := map[string]bool{}
	for _, key := range allowed {
		allow[key] = true
	}
	var unknown []string
	for key := range t {
		if !allow[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, errorf("%s: unknown key(s) %s", where, strings.Join(unknown, ", "))
	}
	return t, nil
}

func optionalText(t map[string]any, key, where string) (string, error) {
	value, present := t[key]
	if !present {
		return "", nil
	}
	return requiredText(value, where)
}

func requiredText(value any, where string) (string, error) {
	text, ok := value.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", errorf("%s must be a non-empty string", where)
	}
	return text, nil
}

func relative(value any, where string, contained bool) (string, error) {
	text, err := requiredText(value, where)
	if err != nil {
		return "", err
	}
	if path.IsAbs(text) || strings.HasPrefix(text, "~") {
		return "", errorf("%s must be relative to the project root", where)
	}
	if contained {
		for _, part := range strings.Split(text, "/") {
			if part == ".." {
				return "", errorf("%s must stay inside the project root", where)
			}
		}
	}
	return text, nil
}

// quoteKey shows a table key the way orai.toml spells it when it needs quotes.
func quoteKey(key string) string {
	if collectionPattern.MatchString(key) {
		return key
	}
	return `"` + key + `"`
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// filePattern validates a collection's file pattern: a glob relative to its folder, such
// as `*.md` (that folder only) or `**/*.md` (subfolders too).
func filePattern(value any, where string) (string, error) {
	pattern, _ := value.(string)
	if pattern == "" || strings.HasPrefix(pattern, "/") || strings.Contains(pattern, "\\") {
		return "", errorf("%s must be a file pattern relative to the folder, such as \"*.md\" or \"**/*.md\"", where)
	}
	// Commas and braces start alternatives too (QMD splits on commas and expands braces).
	for _, part := range strings.FieldsFunc(pattern, func(r rune) bool { return strings.ContainsRune("/,{}", r) }) {
		if strings.TrimSpace(part) == ".." {
			return "", errorf("%s must stay inside the collection folder", where)
		}
	}
	return pattern, nil
}
