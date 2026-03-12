package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/get-tony/ansible-query/internal/query"
)

func newHostsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hosts GROUP [--where var=value]",
		Short: "List hosts in a group",
		Long:  "List hosts belonging to a group, optionally filtered by variable value.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runHosts,
	}
	cmd.Flags().String("where", "", "Filter by var=value (e.g. env=production)")
	// Deprecated: use positional GROUP instead
	cmd.Flags().String("in-group", "", "")
	_ = cmd.Flags().MarkHidden("in-group")
	return cmd
}

func runHosts(c *cobra.Command, args []string) error {
	warnIfRoot(c)
	group, _ := c.Flags().GetString("in-group")
	if len(args) > 0 {
		group = args[0]
	}
	if group == "" {
		return fmt.Errorf("hosts requires GROUP; usage: ansible-query hosts GROUP [--where var=value]")
	}
	where, _ := c.Flags().GetString("where")

	engine, err := loadEngine()
	if err != nil {
		return err
	}

	var res *query.Result
	if where != "" {
		varName, varVal, err := parseWhere(where)
		if err != nil {
			return err
		}
		res = engine.HostsInGroupWhere(group, varName, varVal)
	} else {
		res = engine.HostsInGroup(group)
	}

	printResult(c.OutOrStdout(), res)
	return nil
}

func parseWhere(where string) (varName, varVal string, err error) {
	idx := strings.Index(where, "=")
	if idx < 0 {
		return "", "", fmt.Errorf("--where must be var=value")
	}
	return strings.TrimSpace(where[:idx]), strings.TrimSpace(where[idx+1:]), nil
}
