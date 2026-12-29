package config

import (
	"errors"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// Parse reads and validates orai.toml.
func Parse(data []byte) (*Config, error) {
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, errorf("orai.toml: %v", err)
	}
	return validate(raw)
}

// identity is what the local file may not set: these name the project's mailbox and
// index, and a checkout that changed them would silently stop seeing its own.
var identity = []string{"schema", "name", "session"}

// Overlay reads orai.toml with a local settings file applied over it. The shared file
// must be valid by itself, so a checkout without the local file always works. Then the
// local file's values are laid over it key by key: a table is merged into the shared
// table of the same name, and anything else replaces the shared value. The result is
// validated as a whole, exactly like a single file. Nothing can be removed this way,
// and a list (a lane's tasks) is replaced as a whole.
func Overlay(shared, local []byte) (*Config, error) {
	var base, over map[string]any
	if err := toml.Unmarshal(shared, &base); err != nil {
		return nil, errorf("orai.toml: %v", err)
	}
	if _, err := validate(base); err != nil {
		return nil, err
	}
	if err := toml.Unmarshal(local, &over); err != nil {
		return nil, errorf("%s: %v", LocalName, err)
	}
	for _, key := range identity {
		if _, set := over[key]; set {
			return nil, errorf("%s: `%s` belongs in orai.toml (the project's mailbox and index are named from it)", LocalName, key)
		}
	}
	if _, err := table(over, LocalName, "leader", "roles", "integrations", "jobs"); err != nil {
		return nil, err
	}
	var keys []string
	cfg, err := validate(overlay(base, over, "", &keys))
	if err != nil {
		return nil, errorf("%s, applied over orai.toml: %v", LocalName, err)
	}
	sort.Strings(keys)
	cfg.LocalKeys = keys
	return cfg, nil
}

// overlay returns base with over laid on top, and appends the dotted path of every
// setting over supplied to keys. Neither argument is modified.
func overlay(base, over map[string]any, prefix string, keys *[]string) map[string]any {
	merged := make(map[string]any, len(base)+len(over))
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range over {
		mine, isTable := value.(map[string]any)
		theirs, wasTable := base[key].(map[string]any)
		if isTable && wasTable {
			merged[key] = overlay(theirs, mine, prefix+key+".", keys)
			continue
		}
		merged[key] = value
		*keys = append(*keys, prefix+key)
	}
	return merged
}

func Load(file string) (*Config, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	cfg, err := Parse(data)
	if err != nil {
		return nil, errorf("%s: %v", file, strings.TrimPrefix(err.Error(), "orai.toml: "))
	}
	return cfg, nil
}

// LoadWithLocal reads file and, when localFile exists, applies it over file (see
// Overlay). A missing local file is the normal case and changes nothing.
func LoadWithLocal(file, localFile string) (*Config, error) {
	cfg, err := Load(file)
	if err != nil {
		return nil, err
	}
	local, err := os.ReadFile(localFile)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	shared, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	if cfg, err = Overlay(shared, local); err != nil {
		// The message names the file by its base name; point at the one that was read.
		return nil, errorf("%s", strings.Replace(err.Error(), LocalName, localFile, 1))
	}
	cfg.LocalFile = localFile
	return cfg, nil
}
