package shelf

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/oXpace/orai/internal/doctor"
)

// qmdSkippedDirs are the folders QMD 2.8.3 leaves out of every index (reindexCollection
// in its store.js), along with any file or folder whose name starts with a dot.
var qmdSkippedDirs = []string{"node_modules", ".git", ".cache", "vendor", "dist", "build"}

// skippedByQMD reports whether QMD never indexes rel, a path inside a collection.
func skippedByQMD(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ".") || (i < len(parts)-1 && slices.Contains(qmdSkippedDirs, part)) {
			return true
		}
	}
	return false
}

// qmdDocuments splits Documents into what QMD can index and how many it never will. A
// document two collections cover is indexable when either of them can index it.
func (s *Settings) qmdDocuments() (indexable []string, skipped int) {
	for _, path := range s.Documents() {
		ok := false
		for _, name := range s.collectionNames() {
			rel, err := filepath.Rel(s.Collections[name], path)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			if MatchPattern(s.Patterns[name], filepath.ToSlash(rel)) && !skippedByQMD(rel) {
				ok = true
				break
			}
		}
		if ok {
			indexable = append(indexable, path)
		} else {
			skipped++
		}
	}
	return indexable, skipped
}

// unidentifiable words the failed identity check of an index without documents. QMD's
// status lists no collection that has none, so such an index cannot be told from
// another project's: it is still refused and left untouched, without claiming that it
// is someone else's.
func unidentifiable(status map[string]any, s *Settings) (reason, next string, empty bool) {
	list, listed := status["collections"].([]any)
	if !listed || len(list) > 0 || truthy(status["totalDocuments"]) {
		return "", "", false
	}
	return fmt.Sprintf("port %d serves an index with no indexed documents, so it cannot be identified as this project's", s.Port),
		"If it is this project's: add documents, then `orai shelf stop && orai shelf refresh` (stop only stops this project's server). Otherwise set integrations.shelf.port in orai.toml to a free port",
		true
}

// leftoverServer is the check for a QMD daemon this project started before QMD was
// turned off. It reads the PID file only: the built-in engine opens no port.
func leftoverServer(s *Settings) (doctor.Check, bool) {
	data, err := os.ReadFile(s.PIDFile())
	if err != nil {
		return doctor.Check{}, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil || pid <= 0 {
		return doctor.Check{}, false
	}
	// Signal 0 only asks whether the process exists.
	if err := syscall.Kill(pid, 0); err != nil && !errors.Is(err, syscall.EPERM) {
		return doctor.Check{}, false
	}
	return doctor.New("shelf.server", doctor.Degraded,
		fmt.Sprintf("QMD is off, but the server this project started (PID %d) may still be running", pid),
		"`orai shelf stop`"), true
}
