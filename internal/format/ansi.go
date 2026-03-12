package format

import (
	"io"
	"os"

	"golang.org/x/term"
)

// isTerminalANSI returns true if w is a terminal (via golang.org/x/term).
func isTerminalANSI(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		return term.IsTerminal(int(f.Fd()))
	}
	return false
}
