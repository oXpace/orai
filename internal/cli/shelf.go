package cli

import (
	"github.com/oXpace/orai/internal/doctor"
)

var shelfActions = map[string]bool{"init": true, "recover": true, "sync": true, "refresh": true, "check": true, "stop": true}

const shelfHelp = `usage: orai shelf init|recover|sync|refresh|check|stop [--project PATH]

The shelf makes this project's Markdown documents searchable with ` + "`orai search`" + `.
The standard engine is the built-in keyword search: nothing to install, start or sync,
and the commands here are not needed.

They run QMD, the optional engine for meaning search, where it is on: orai.toml says
engine = "qmd", or names no engine and this computer has an index from Orai 0.6 or
earlier. engine = "builtin" turns it off (then ` + "`orai shelf stop`" + `). With QMD, role
sessions also reach the shelf as the MCP server ` + "`shelf`" + `, the index lives in
.orai/shelf and the server listens on 127.0.0.1.

  init      first time: build the index and embeddings, start the server, verify
  recover   start the server again (after a reboot) without rebuilding, apply the
            contexts in orai.toml, verify
  sync      after editing documents: re-index what changed and verify. The server
            keeps running (it is started if it was down); searches see the change
            at once
  refresh   after changing the collections in orai.toml: drop or re-register them,
            re-index, start and verify. Needs the server stopped first
  check     verify the running server end to end; changes nothing
  stop      stop this project's server

turning QMD on:
  1. Install QMD:  mise use -g 'npm:@tobilu/qmd[node=24]'   (orai setup does it after step 2)
  2. Put engine = "qmd" under [integrations.shelf] in orai.toml.
  3. orai shelf init
     The first run downloads the embedding model (about 0.6 GB) into ~/.cache/qmd;
     the first real search downloads the search models (about 2 GB). Projects share them.
  With QMD on, ` + "`orai setup`" + ` does step 3 for you.

searching:
  orai search '<words or a question>' --in docs     (works for any agent, role or not)

after editing documents (QMD; the built-in search reads the files each time):
  While a role session runs, Orai syncs by itself a few seconds after the documents
  change (log: .orai/shelf/autosync.log). One role's process looks for the whole
  project; autosync = false under [integrations.shelf] turns it off, also for running
  sessions (orai.local.toml for this computer only). Outside sessions:
  orai shelf sync
  (no restart: sessions connected to the shelf stay connected)

settings, in orai.toml under [integrations.shelf]:
  engine = "qmd"                            turn QMD on ("builtin" turns it off)
  collections = { docs = "docs" }           name = folder (relative): every .md under it
  [integrations.shelf.collections]          or one line per collection, to split a folder:
  core = { path = "docs", pattern = "*.md" }    only the files directly in docs/
  adr  = "docs/adr"                             everything under docs/adr
                                After changing them: orai shelf stop && orai shelf refresh
  port = 18181                  fixes the server port (the default is derived from the
                                project path). Set it when the address is written in a
                                settings file, as below
  embed_model = "hf:..."        read by the first ` + "`orai shelf init`" + ` only
  [integrations.shelf.smoke]    lex, vec, expect: a query pair and the document (path
                                from the project folder) they must return, checked by
                                ` + "`orai doctor --deep`" + `
  [integrations.shelf.context]  what the documents under a folder are for, one line per
  "docs/adr" = "..."            folder (path from the project folder; "." is everything).
                                Search results carry it as ` + "`context`" + `, so a reader can tell
                                a decision record from a spec before opening either. It
                                does not change what is found. After changing it:
                                orai shelf recover (no stop, nothing is re-indexed).
                                Once the table exists the index holds exactly what it
                                declares; without it Orai leaves contexts alone

reading results:
  A result names a document as <collection>/<path inside it>; the collection's folder
  is in orai.toml. Not every client hands its model the whole result (context, snippet,
  or the text a ` + "`get`" + ` returns), so find with the shelf, then read the file itself.
  What each provider was seen to pass on: ` + doctor.DocsURL + `/compatibility.md

outside role sessions (a desktop app, a plain claude or codex):
  Role sessions are connected by Orai. Anything else reads the project's own MCP
  settings, so write the server there under the name ` + "`shelf`" + `:
    .codex/config.toml    [mcp_servers.shelf]
                          url = "http://127.0.0.1:<port>/mcp"
    Claude Code           claude mcp add --transport http --scope project shelf <url>
  ` + "`orai doctor`" + ` (shelf.registration) prints the exact address and checks that what
  those files say still matches it.

More: ` + doctor.DocsURL + `/operations.md
`
