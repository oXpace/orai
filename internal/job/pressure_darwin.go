package job

import "syscall"

// systemPressure reads kern.memorystatus_vm_pressure_level: 1 normal, 2 warn, 4 critical
// (the values of DISPATCH_MEMORYPRESSURE_*). Measured on an Apple Silicon Mac with
// 32GiB, two processes filling memory took it 1 → 2 → 4, and it was back at 1 within a
// second of their end.
func systemPressure() (int, bool) {
	level, err := syscall.SysctlUint32("kern.memorystatus_vm_pressure_level")
	if err != nil || level == 0 {
		return 0, false
	}
	return int(level), true
}
