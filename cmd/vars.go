package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/get-tony/ansible-query/internal/query"
)

func newVarsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vars",
		Short: "Show variables for a host or group",
		Long:  "Show variables for a host or group. Use subcommands: vars host HOST, vars group GROUP.",
		RunE:  runVars,
	}

	cmd.AddCommand(newVarsHostCmd())
	cmd.AddCommand(newVarsGroupCmd())

	// Legacy flags (hidden, deprecated)
	fh := cmd.Flags().String("for-host", "", "Host name (deprecated: use 'vars host HOST')")
	fg := cmd.Flags().String("in-group", "", "Group name (deprecated: use 'vars group GROUP')")
	_ = cmd.Flags().MarkHidden("for-host")
	_ = cmd.Flags().MarkHidden("in-group")

	_ = fh
	_ = fg
	return cmd
}

func runVars(c *cobra.Command, args []string) error {
	host, _ := c.Flags().GetString("for-host")
	group, _ := c.Flags().GetString("in-group")

	if host != "" || group != "" {
		if host != "" && group != "" {
			return fmt.Errorf("cannot specify both --for-host and --in-group")
		}
		c.PrintErrln("deprecated: --for-host/--in-group are deprecated, use 'vars host HOST' or 'vars group GROUP'")
		return runVarsLegacy(c, host, group)
	}

	return fmt.Errorf("use 'vars host HOST' or 'vars group GROUP'")
}

func runVarsLegacy(c *cobra.Command, host, group string) error {
	warnIfRoot(c)
	engine, err := loadEngine()
	if err != nil {
		return err
	}
	var res *query.Result
	if host != "" {
		res = engine.VarsForHost(host)
	} else {
		res = engine.VarsInGroup(group)
	}
	printResult(c.OutOrStdout(), res)
	return nil
}

func newVarsHostCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "host HOST",
		Short: "Show variables for a host",
		Long:  "Show variables for the given host (with inheritance from groups).",
		Args:  cobra.ExactArgs(1),
		RunE:  runVarsHost,
	}
}

func runVarsHost(c *cobra.Command, args []string) error {
	warnIfRoot(c)
	engine, err := loadEngine()
	if err != nil {
		return err
	}
	res := engine.VarsForHost(args[0])
	printResult(c.OutOrStdout(), res)
	return nil
}

func newVarsGroupCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "group GROUP",
		Short: "Show variables for a group",
		Long:  "Show variables for the given group (with inheritance from parent groups).",
		Args:  cobra.ExactArgs(1),
		RunE:  runVarsGroup,
	}
}

func runVarsGroup(c *cobra.Command, args []string) error {
	warnIfRoot(c)
	engine, err := loadEngine()
	if err != nil {
		return err
	}
	res := engine.VarsInGroup(args[0])
	printResult(c.OutOrStdout(), res)
	return nil
}
