package format

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"

	"github.com/olekukonko/tablewriter"
	"github.com/olekukonko/tablewriter/tw"
	"golang.org/x/term"
)

// Mode is the output format.
type Mode int

const (
	ModeTable Mode = iota
	ModeTree
	ModeJSON
)

// Printer formats query results.
type Printer struct {
	Mode     Mode
	NoColor  bool
	out      io.Writer
	useColor bool
}

// NewPrinter creates a printer.
func NewPrinter(w io.Writer, mode Mode, noColor bool) *Printer {
	return &Printer{
		Mode:     mode,
		NoColor:  noColor,
		out:      w,
		useColor: !noColor && IsTerminal(w),
	}
}

// Result is the query result to print.
type Result struct {
	Hosts  []string
	Groups []string
	Vars   map[string]string
}

// Print writes the result to the printer's output.
func (p *Printer) Print(r *Result) {
	switch p.Mode {
	case ModeJSON:
		p.printJSON(r)
	case ModeTree:
		p.printTree(r)
	default:
		p.printTable(r)
	}
}

func (p *Printer) printTable(r *Result) {
	if len(r.Hosts) > 0 {
		table := tablewriter.NewWriter(p.out)
		table.Header([]string{"Host"})
		for _, h := range r.Hosts {
			table.Append([]string{h})
		}
		table.Render()
		return
	}
	if len(r.Groups) > 0 {
		table := tablewriter.NewWriter(p.out)
		table.Header([]string{"Group"})
		for _, g := range r.Groups {
			table.Append([]string{g})
		}
		table.Render()
		return
	}
	if len(r.Vars) > 0 {
		table := tablewriter.NewWriter(p.out)
		table.Header([]string{"Variable", "Value"})
		// Constrain table width so long values wrap instead of stretching across the screen
		if width := outputWidth(p.out); width > 0 {
			table.Options(
				tablewriter.WithTableMax(width),
				tablewriter.WithRowAutoWrap(tw.WrapNormal),
			)
		}
		keys := make([]string, 0, len(r.Vars))
		for k := range r.Vars {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			table.Append([]string{k, r.Vars[k]})
		}
		table.Render()
		return
	}
	fmt.Fprintln(p.out, "(no results)")
}

func (p *Printer) printTree(r *Result) {
	for _, h := range r.Hosts {
		fmt.Fprintf(p.out, "  |--%s\n", h)
	}
	for _, g := range r.Groups {
		fmt.Fprintf(p.out, "  |--%s\n", g)
	}
	for k, v := range r.Vars {
		fmt.Fprintf(p.out, "  |--%s = %s\n", k, v)
	}
	if len(r.Hosts) == 0 && len(r.Groups) == 0 && len(r.Vars) == 0 {
		fmt.Fprintln(p.out, "(no results)")
	}
}

func (p *Printer) printJSON(r *Result) {
	enc := json.NewEncoder(p.out)
	enc.SetIndent("", "  ")
	if len(r.Hosts) > 0 {
		_ = enc.Encode(map[string]interface{}{"hosts": r.Hosts})
		return
	}
	if len(r.Groups) > 0 {
		_ = enc.Encode(map[string]interface{}{"groups": r.Groups})
		return
	}
	if len(r.Vars) > 0 {
		_ = enc.Encode(map[string]interface{}{"vars": r.Vars})
		return
	}
	_, _ = p.out.Write([]byte("null\n"))
}

// outputWidth returns the preferred max width for table output. Uses terminal
// width when w is a TTY, otherwise returns 120.
func outputWidth(w io.Writer) int {
	if f, ok := w.(*os.File); ok {
		if width, _, err := term.GetSize(int(f.Fd())); err == nil && width > 0 {
			return width
		}
	}
	return 120
}

// IsTerminal returns true if w is a terminal (for color detection).
func IsTerminal(w io.Writer) bool {
	return isTerminalANSI(w)
}
