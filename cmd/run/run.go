// File run.go: loads the unified configuration and owns signal cancellation for one engine
// run.

package run

import (
	"errors"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"paqet/internal/engine"
)

// confPath selects the endpoint configuration used by the command.
var confPath string

// check selects preparation-only validation instead of binding sockets or installing rules.
var check bool
var stdio bool

// init registers command options or initializes module-wide lookup/pool state once before
// runtime work begins.
func init() {
	Cmd.Flags().StringVarP(&confPath, "config", "c", "config.yaml", "Path to the configuration file")
	Cmd.Flags().BoolVar(&stdio, "stdio", false, "Control the core with JSON requests on stdin and replies on stdout")
	Cmd.Flags().BoolVar(&check, "check", false, "Validate configuration and discovered network settings, then exit")
}

// Cmd registers the run command, including its options and explicit error propagation.
var Cmd = &cobra.Command{
	Use:   "run",
	Short: "Runs the Linux KCP tunnel and configured port forwards",
	Long:  `Reads a configuration file or, with --stdio, accepts JSON control requests.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if stdio && (check || cmd.Flags().Changed("config")) {
			return errors.New("--stdio takes its configuration from apply requests")
		}
		if check {
			if _, err := engine.Load(confPath); err != nil {
				return err
			}
			cmd.Println("configuration valid")
			return nil
		}
		ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		if stdio {
			return engine.RunStdio(ctx, cmd.InOrStdin(), cmd.OutOrStdout())
		}
		return engine.RunFile(ctx, confPath)
	},
}
