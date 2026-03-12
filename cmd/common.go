package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"golang.org/x/term"

	"github.com/get-tony/ansible-query/internal/format"
	"github.com/get-tony/ansible-query/internal/parser"
	"github.com/get-tony/ansible-query/internal/query"
)

func warnIfRoot(c *cobra.Command) {
	if os.Geteuid() == 0 {
		c.PrintErrln("Warning: running as root is unnecessary. Consider using an unprivileged user.")
	}
}

// loadEngine reads inventory from --graph-file or stdin and returns an engine.
func loadEngine() (*query.Engine, error) {
	graphFile := viper.GetString("graph_file")
	if graphFile == "" && term.IsTerminal(int(os.Stdin.Fd())) {
		return nil, fmt.Errorf("no inventory provided: pipe ansible-inventory --graph --vars to stdin or use --graph-file")
	}

	var r *os.File
	if graphFile != "" {
		f, err := os.Open(graphFile)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	} else {
		r = os.Stdin
	}

	inv, err := parser.Parse(r)
	if err != nil {
		return nil, err
	}
	return query.NewEngine(inv), nil
}

func printResult(w io.Writer, res *query.Result) {
	mode := format.ModeTable
	if viper.GetBool("json") {
		mode = format.ModeJSON
	}
	pr := format.NewPrinter(w, mode, viper.GetBool("no_color"))
	pr.Print(&format.Result{
		Hosts:  res.Hosts,
		Groups: res.Groups,
		Vars:   res.Vars,
	})
}
