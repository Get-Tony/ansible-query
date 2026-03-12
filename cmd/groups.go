package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newGroupsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "groups HOST",
		Short: "List groups containing a host",
		Long:  "List groups that contain the given host.",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runGroups,
	}
	// Deprecated: use positional HOST instead
	cmd.Flags().String("containing-host", "", "")
	_ = cmd.Flags().MarkHidden("containing-host")
	return cmd
}

func runGroups(c *cobra.Command, args []string) error {
	warnIfRoot(c)
	host, _ := c.Flags().GetString("containing-host")
	if len(args) > 0 {
		host = args[0]
	}
	if host == "" {
		return fmt.Errorf("groups requires HOST; usage: ansible-query groups HOST")
	}

	engine, err := loadEngine()
	if err != nil {
		return err
	}

	res := engine.GroupsContainingHost(host)
	printResult(c.OutOrStdout(), res)
	return nil
}
