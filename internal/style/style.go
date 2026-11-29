// Package style colors what a person reads in a terminal. Color is off when the output
// is not a terminal, NO_COLOR is set (https://no-color.org) or TERM is "dumb", so pipes,
// logs and tests get plain text.
package style

import (
	"io"
	"os"
)

const (
	Bold   = "1"
	Dim    = "2"
	Red    = "31"
	Green  = "32"
	Yellow = "33"
)

// Terminal reports whether w is a terminal; tests replace it.
var Terminal = func(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Enabled reports whether text written to w may be colored.
func Enabled(w io.Writer) bool {
	return os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb" && Terminal(w)
}

// Paint wraps text in the given style when on.
func Paint(on bool, code, text string) string {
	if !on || text == "" {
		return text
	}
	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
