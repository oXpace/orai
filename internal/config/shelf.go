package config

import (
	"path"
	"sort"
	"strings"
)

// Smoke is a query whose expected document proves the shelf serves this project.
type Smoke struct{ Lex, Vec, Expect string }

type Shelf struct {
	Engine string
	// AutoSyncOff is `autosync = false`: role sessions do not keep a QMD index in step.
	AutoSyncOff bool
	Collections map[string]string // name -> relative folder
	Patterns    map[string]string // name -> file pattern inside the folder (DefaultPattern unless set)
	Port        int               // 0 = derived from the project id
	EmbedModel  string
	Smoke       *Smoke
	// Context says what the documents under a folder are for: project-relative path ->
	// one line, which search results then carry. nil when the table is absent, and Orai
	// then leaves whatever descriptions the index has alone.
	Context map[string]string
}

// Within reports whether folder is base or lies under it, and its path from base (""
// for base itself). Both are slash paths relative to the project root.
func Within(base, folder string) (string, bool) {
	base, folder = path.Clean(base), path.Clean(folder)
	switch {
	case folder == base:
		return "", true
	case base == ".":
		return folder, true
	case strings.HasPrefix(folder, base+"/"):
		return folder[len(base)+1:], true
	}
	return "", false
}

// ContextPlan turns the declared descriptions into what each collection holds: collection
// -> path inside it ("" for its root) -> text. A description is keyed by folder, not by
// collection, so it survives a change in how the folders are split into collections: it
// lands in every collection that contains the folder, and on the root of every
// collection the folder contains. Descriptions that meet on one root are joined from
// the outermost folder inwards, the order in which the engine reads nested ones.
func (s *Shelf) ContextPlan() map[string]map[string]string {
	folders := make([]string, 0, len(s.Context))
	for folder := range s.Context {
		folders = append(folders, folder)
	}
	sort.Slice(folders, func(i, j int) bool {
		if len(folders[i]) != len(folders[j]) {
			return len(folders[i]) < len(folders[j])
		}
		return folders[i] < folders[j]
	})
	plan := map[string]map[string]string{}
	for name, root := range s.Collections {
		for _, folder := range folders {
			inner, inside := Within(root, folder)
			if _, around := Within(folder, root); !inside && !around {
				continue
			}
			if plan[name] == nil {
				plan[name] = map[string]string{}
			}
			if earlier := plan[name][inner]; earlier != "" {
				plan[name][inner] = earlier + " / " + s.Context[folder]
			} else {
				plan[name][inner] = s.Context[folder]
			}
		}
	}
	return plan
}

// parseShelf reads the document search table. where is its name in the file
// (integrations.shelf) so errors point at it.
func parseShelf(value any, where string) (*Shelf, error) {
	t, err := table(value, where, "engine", "autosync", "collections", "port", "embed_model", "smoke", "context")
	if err != nil {
		return nil, err
	}
	shelf := &Shelf{Collections: map[string]string{"docs": "docs"}, Patterns: map[string]string{"docs": DefaultPattern}}
	if raw, ok := t["engine"]; ok {
		engine, _ := raw.(string)
		if !contains(ShelfEngines, engine) {
			return nil, errorf("%s.engine must be one of: %s", where, strings.Join(ShelfEngines, ", "))
		}
		shelf.Engine = engine
	}
	if raw, ok := t["autosync"]; ok {
		on, isBool := raw.(bool)
		if !isBool {
			return nil, errorf("%s.autosync must be true or false", where)
		}
		shelf.AutoSyncOff = !on
	}
	if raw, ok := t["collections"]; ok {
		collections, isTable := raw.(map[string]any)
		if !isTable || len(collections) == 0 {
			return nil, errorf("%s.collections must map at least one name to a folder", where)
		}
		shelf.Collections, shelf.Patterns = map[string]string{}, map[string]string{}
		for key, value := range collections {
			if !collectionPattern.MatchString(key) {
				return nil, errorf("%s.collections: invalid collection name %q", where, key)
			}
			// Either a folder, or { path = folder, pattern = glob } to take only part of it.
			at := where + ".collections." + key
			folder, pattern := value, any(DefaultPattern)
			if entry, isTable := value.(map[string]any); isTable {
				if entry, err = table(entry, at, "path", "pattern"); err != nil {
					return nil, err
				}
				folder = entry["path"]
				if raw, ok := entry["pattern"]; ok {
					pattern = raw
				}
				at += ".path"
			}
			if shelf.Collections[key], err = relative(folder, at, true); err != nil {
				return nil, err
			}
			if shelf.Patterns[key], err = filePattern(pattern, where+".collections."+key+".pattern"); err != nil {
				return nil, err
			}
		}
	}
	if raw, ok := t["port"]; ok {
		port, isInt := raw.(int64)
		if !isInt || port < 1024 || port > 65535 {
			return nil, errorf("%s.port must be an integer between 1024 and 65535", where)
		}
		shelf.Port = int(port)
	}
	if shelf.EmbedModel, err = optionalText(t, "embed_model", where+".embed_model"); err != nil {
		return nil, err
	}
	if raw, ok := t["smoke"]; ok {
		s, err := table(raw, where+".smoke", "lex", "vec", "expect")
		if err != nil {
			return nil, err
		}
		smoke := &Smoke{}
		for key, target := range map[string]*string{"lex": &smoke.Lex, "vec": &smoke.Vec, "expect": &smoke.Expect} {
			if *target, err = requiredText(s[key], where+".smoke."+key); err != nil {
				return nil, err
			}
		}
		shelf.Smoke = smoke
	}
	if raw, ok := t["context"]; ok {
		entries, isTable := raw.(map[string]any)
		if !isTable {
			return nil, errorf("%s.context must map folders to one-line descriptions", where)
		}
		shelf.Context = map[string]string{}
		for key, value := range entries {
			at := where + ".context." + quoteKey(key)
			folder, err := relative(key, at, true)
			if err != nil {
				return nil, err
			}
			folder = path.Clean(folder)
			text, err := requiredText(value, at)
			if err != nil {
				return nil, err
			}
			// One line: the engine lists descriptions line by line, and takes a leading
			// dash for an option.
			if text = strings.TrimSpace(text); strings.ContainsAny(text, "\r\n") || strings.HasPrefix(text, "-") {
				return nil, errorf("%s must be one line of text that does not start with a dash", at)
			}
			if _, twice := shelf.Context[folder]; twice {
				return nil, errorf("%s names the folder %s a second time", at, folder)
			}
			shelf.Context[folder] = text
		}
		for folder := range shelf.Context {
			used := false
			for _, root := range shelf.Collections {
				_, inside := Within(root, folder)
				_, around := Within(folder, root)
				used = used || inside || around
			}
			if !used {
				return nil, errorf("%s.context.%s is not part of any collection: use a collection folder, or a path inside or around one", where, quoteKey(folder))
			}
		}
	}
	return shelf, nil
}
