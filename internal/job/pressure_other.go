//go:build !darwin && !linux

package job

func systemPressure() (int, bool) { return 0, false }
