package project

import "testing"

func TestNextNamesTheProjectAndTheUser(t *testing.T) {
	far := Next{Project: "/tmp/it's a dir"}
	const at = `orai --project '/tmp/it'"'"'s a dir' `
	for _, c := range []struct{ got, want string }{
		{Next{}.Command("orai inbox <ID>"), "orai inbox <ID>"},
		{Next{}.Guidance("run `orai setup`"), "run `orai setup`"},
		{far.Command("orai dev"), at + "dev"},
		{far.Command("dev 터미널에서 fg"), "dev 터미널에서 fg"},
		{Next{Project: "/a/b"}.Command("orai board --json"), "orai --project /a/b board --json"},
		{Next{User: true}.Command("orai inbox --open"), "orai inbox --open --as user"},
		{Next{User: true}.Command("orai board --json"), "orai board --json"},
		{Next{User: true}.Command("orai review approve x | orai review changes x '<고칠 것>'"),
			"orai review approve x --as user | orai review changes x '<고칠 것>' --as user"},
		{Next{Project: "/a", User: true}.Command("orai reply x '<답>'"), "orai --project /a reply x '<답>' --as user"},
		{far.Guidance("`orai shelf stop && orai shelf sync`; orai never fetches"), "`" + at + "shelf stop && " + at + "shelf sync`; orai never fetches"},
		{Next{Project: "/a"}.Guidance("orai shelf sync (after adding: orai shelf refresh)"), "orai --project /a shelf sync (after adding: orai --project /a shelf refresh)"},
		{far.Guidance("edit orai.toml, `mise use github:oXpace/orai`, `orai job detach -- X`"), "edit orai.toml, `mise use github:oXpace/orai`, `orai job detach -- X`"},
	} {
		if c.got != c.want {
			t.Errorf("got  %s\nwant %s", c.got, c.want)
		}
	}
}
