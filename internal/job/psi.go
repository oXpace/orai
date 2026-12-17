package job

import (
	"fmt"
	"strings"
)

// psiLevel reads Linux PSI memory text on macOS's scale (see systemPressure on Linux).
func psiLevel(text string) (int, bool) {
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "some" || !strings.HasPrefix(fields[1], "avg10=") {
			continue
		}
		var avg float64
		if _, err := fmt.Sscan(strings.TrimPrefix(fields[1], "avg10="), &avg); err != nil {
			return 0, false
		}
		switch {
		case avg >= 40:
			return 4, true
		case avg >= 10:
			return 2, true
		}
		return 1, true
	}
	return 0, false
}
