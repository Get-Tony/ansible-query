package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var rootCmd *cobra.Command

// Execute runs the root command with the given version.
func Execute(version string) {
	rootCmd = newRootCmd(version)
	if err := rootCmd.Execute(); err != nil {
		rootCmd.PrintErrf("error: %v\n", err)
		rootCmd.SilenceUsage = true
		rootCmd.SilenceErrors = true
	}
}

func newRootCmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "ansible-query",
		Short: "CLI query engine for ansible-inventory --graph --vars",
		Long:  "Query ansible-inventory graph output. Pipe inventory or use --graph-file. Use subcommands: hosts, groups, vars.",
	}
	cmd.Version = version
	cmd.SetVersionTemplate("{{.Version}}\n")
	cmd.Flags().BoolP("version", "v", false, "Print version")

	flags := cmd.PersistentFlags()
	flags.String("graph-file", "", "Path to inventory.graph file")
	flags.Bool("json", false, "JSON output format")
	flags.Bool("no-color", false, "Disable ANSI colors")
	_ = viper.BindPFlag("graph_file", flags.Lookup("graph-file"))
	_ = viper.BindPFlag("json", flags.Lookup("json"))
	_ = viper.BindPFlag("no_color", flags.Lookup("no-color"))
	viper.SetEnvPrefix("ANSIBLE_QUERY")
	viper.AutomaticEnv()

	cmd.AddCommand(newHostsCmd())
	cmd.AddCommand(newGroupsCmd())
	cmd.AddCommand(newVarsCmd())
	cmd.AddCommand(newCompletionCmd())

	return cmd
}

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate completion script",
		Long: `To load completions:
  Bash:  source <(ansible-query completion bash)
  Zsh:   source <(ansible-query completion zsh)
  Fish:  ansible-query completion fish | source`,
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			switch args[0] {
			case "bash":
				return c.Root().GenBashCompletion(os.Stdout)
			case "zsh":
				return c.Root().GenZshCompletion(os.Stdout)
			case "fish":
				return c.Root().GenFishCompletion(os.Stdout, true)
			case "powershell":
				return c.Root().GenPowerShellCompletionWithDesc(os.Stdout)
			default:
				return fmt.Errorf("unsupported shell: %q (use bash, zsh, fish, or powershell)", args[0])
			}
		},
	}
}
