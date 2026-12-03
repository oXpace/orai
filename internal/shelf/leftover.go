package shelf

import (
	"os"
	"strconv"
	"strings"
	"syscall"

	"github.com/oXpace/orai/internal/project"
)

// What an earlier QMD setup can leave behind once the built-in search is in use; read
// by the setup migrations, never changed here.

// Registration is a shelf MCP server written in one of the project's own settings files.
type Registration struct{ File, Name string }

// LeftoverRegistrations are the shelf entries in the project's MCP settings files (by
// name, or by this project's shelf address) while the built-in search is in use.
func LeftoverRegistrations(p *project.Project) []Registration {
	if p.Config.Shelf == nil || UsesQMD(p) {
		return nil
	}
	s := NewSettings(p)
	entries, _ := localEntries(p.Root)
	var found []Registration
	for _, e := range entries {
		if e.Name == ServerName || sameEndpoint(e.URL, s.Port) {
			found = append(found, Registration{File: e.File, Name: e.Name})
		}
	}
	return found
}

// LeftoverServer is the PID of this project's QMD server, alive while the built-in
// search is in use; 0 when there is none.
func LeftoverServer(p *project.Project) int {
	if p.Config.Shelf == nil || UsesQMD(p) {
		return 0
	}
	data, err := os.ReadFile(NewSettings(p).PIDFile())
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return 0
	}
	pid, err := strconv.Atoi(fields[0])
	if err != nil || pid <= 0 || syscall.Kill(pid, 0) != nil {
		return 0
	}
	return pid
}

// IndexDir is where this project keeps its QMD index on this computer.
func IndexDir(p *project.Project) string { return NewSettings(p).Directory }
