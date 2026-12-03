package setup

import (
	"strings"
	"testing"
)

func TestSetTOMLKeyChangesOnlyThatLine(t *testing.T) {
	text := "# shared\nschema = 2\n\n[integrations.shelf]\nengine = \"qmd\" # chosen\nport = 1\n\n[integrations.shelf.smoke]\nlex = \"x\"\n"
	got, err := SetTOMLKey(text, "integrations.shelf", "engine", `"builtin"`)
	if err != nil || got != strings.Replace(text, `engine = "qmd"`, `engine = "builtin"`, 1) {
		t.Fatalf("replace: %q %v", got, err)
	}
	noKey := "[integrations.shelf]\nport = 1\n\n[integrations.shelf.smoke]\nlex = \"x\"\n"
	got, err = SetTOMLKey(noKey, "integrations.shelf", "engine", `"qmd"`)
	if err != nil || got != "[integrations.shelf]\nengine = \"qmd\"\nport = 1\n\n[integrations.shelf.smoke]\nlex = \"x\"\n" {
		t.Fatalf("add under the header, not under the subtable: %q %v", got, err)
	}
	got, err = SetTOMLKey("# mine\n", "integrations.shelf", "engine", `"builtin"`)
	if err != nil || got != "# mine\n\n[integrations.shelf]\nengine = \"builtin\"\n" {
		t.Fatalf("new table: %q %v", got, err)
	}
	if got, err := SetTOMLKey("", "integrations.shelf", "engine", `"builtin"`); err != nil || got != "[integrations.shelf]\nengine = \"builtin\"\n" {
		t.Fatalf("empty file: %q %v", got, err)
	}
	for _, odd := range []string{"integrations.shelf.engine = \"qmd\"\n", "[integrations]\nshelf = { engine = \"qmd\" }\n"} {
		if _, err := SetTOMLKey(odd, "integrations.shelf", "engine", `"builtin"`); err == nil {
			t.Fatalf("edited %q", odd)
		}
	}
}

func TestTableAndBlockEdits(t *testing.T) {
	text := "a = 1 # keep\n"
	if got := AppendTOMLTable(text, "integrations.openspec"); got != "a = 1 # keep\n\n[integrations.openspec]\n" || !HasTOMLTable(got, "integrations.openspec") {
		t.Fatalf("append %q", got)
	}
	codex := "[mcp_servers.other]\ncommand = \"x\"\n\n[mcp_servers.shelf]\nurl = \"http://127.0.0.1:1/mcp\"\n\n[mcp_servers.shelf.env]\nA = \"1\"\n\n[profile]\nx = 1\n"
	got, removed := RemoveTOMLTable(codex, "mcp_servers.shelf")
	if !removed || got != "[mcp_servers.other]\ncommand = \"x\"\n\n[profile]\nx = 1\n" {
		t.Fatalf("remove table %q", got)
	}
	doc := "mine\n<!-- CODEGRAPH_START -->\nuse codegraph\n<!-- CODEGRAPH_END -->\nmore mine\n"
	if got, ok := RemoveBlock(doc, "<!-- CODEGRAPH_START -->", "<!-- CODEGRAPH_END -->"); !ok || got != "mine\nmore mine\n" {
		t.Fatalf("block %q", got)
	}
	if _, ok := RemoveBlock("<!-- CODEGRAPH_START -->\nno end\n", "<!-- CODEGRAPH_START -->", "<!-- CODEGRAPH_END -->"); ok {
		t.Fatal("removed an unpaired block")
	}
}

func TestRemovePromptHookKeepsOtherHooks(t *testing.T) {
	data := []byte(`{"model":"x","hooks":{"UserPromptSubmit":[{"hooks":[{"type":"command","command":"codegraph context"},{"type":"command","command":"other"}]}],"Stop":[{"hooks":[]}]}}`)
	out, removed, err := RemovePromptHook(data, "codegraph")
	if err != nil || !removed || strings.Contains(string(out), "codegraph") || !strings.Contains(string(out), `"other"`) || !strings.Contains(string(out), `"Stop"`) {
		t.Fatalf("%s %v %v", out, removed, err)
	}
	if _, removed, _ := RemovePromptHook([]byte(`{"hooks":{}}`), "codegraph"); removed {
		t.Fatal("nothing to remove")
	}
}
