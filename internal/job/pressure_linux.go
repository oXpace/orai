package job

import (
	"os"
)

// systemPressure reads /proc/pressure/memory (PSI) on macOS's scale: "some avg10" (the
// share of the last 10s some task stalled on memory) from 10% is warn (2), from 40%
// critical (4), else normal (1). systemd-oomd's default kill limit is 60% over 10s, so
// these hold new jobs well before it acts.
func systemPressure() (int, bool) {
	data, err := os.ReadFile("/proc/pressure/memory")
	if err != nil {
		return 0, false
	}
	return psiLevel(string(data))
}
