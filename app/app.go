package app

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	serveAddrKey     = "serve.addr"
	serveDirKey      = "serve.dir"
	serveVerboseKey  = "serve.verbose"
	replayTargetKey  = "replay.target"
	replayVerboseKey = "replay.verbose"
)

var errMissingCommand = errors.New("missing command")

func Run(args []string, version string) int {
	configureViper()

	root := newRootCommand(version)
	root.SetArgs(args)

	err := root.Execute()
	if err != nil {
		if !errors.Is(err, errMissingCommand) {
			fmt.Fprintln(os.Stderr, err)
		}
		return 1
	}

	return 0
}

func configureViper() {
	viper.SetEnvPrefix("SNAGO")
	replacer := strings.NewReplacer("-", "_", ".", "_")
	viper.SetEnvKeyReplacer(replacer)
	viper.AutomaticEnv()
	viper.SetDefault(serveAddrKey, ":7624")
	viper.SetDefault(serveDirKey, "./captures")
	viper.SetDefault(serveVerboseKey, false)
	viper.SetDefault(replayTargetKey, "")
	viper.SetDefault(replayVerboseKey, false)
}

type rootCommand struct {
	version     string
	showVersion bool
}

func newRootCommand(version string) *cobra.Command {
	handler := &rootCommand{
		version: version,
	}

	cmd := &cobra.Command{
		Use:           "snago",
		Short:         "HTTP request capture & replay",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          handler.run,
	}
	cmd.Flags().BoolVarP(&handler.showVersion, "version", "v", false, "print version")
	cmd.AddCommand(newServeCommand())
	cmd.AddCommand(newReplayCommand())
	cmd.AddCommand(newInspectCommand())
	cmd.AddCommand(newVersionCommand(version))

	return cmd
}

func (c *rootCommand) run(cmd *cobra.Command, args []string) error {
	if c.showVersion {
		fmt.Println("snago", c.version)
		return nil
	}

	err := cmd.Help()
	if err != nil {
		return err
	}

	return errMissingCommand
}

type serveCommand struct {
	addr    string
	dir     string
	verbose bool
	noBody  bool
}

func newServeCommand() *cobra.Command {
	handler := &serveCommand{
		addr:    viper.GetString(serveAddrKey),
		dir:     viper.GetString(serveDirKey),
		verbose: viper.GetBool(serveVerboseKey),
	}

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start capturing requests",
		Args:  cobra.NoArgs,
		RunE:  handler.run,
	}
	cmd.Flags().StringVar(&handler.addr, "addr", handler.addr, "listen address")
	cmd.Flags().StringVar(&handler.dir, "dir", handler.dir, "output directory for captured requests")
	cmd.Flags().BoolVar(&handler.verbose, "verbose", handler.verbose, "print full request details for each capture")
	cmd.Flags().BoolVar(&handler.noBody, "no-body", false, "hide request body from verbose output")

	return cmd
}

func (c *serveCommand) run(cmd *cobra.Command, args []string) error {
	return runServe(c.addr, c.dir, c.verbose, c.noBody)
}

type replayCommand struct {
	target  string
	verbose bool
}

func newReplayCommand() *cobra.Command {
	handler := &replayCommand{
		target:  viper.GetString(replayTargetKey),
		verbose: viper.GetBool(replayVerboseKey),
	}

	cmd := &cobra.Command{
		Use:   "replay <file.gob>",
		Short: "Replay a captured request",
		Args:  cobra.ExactArgs(1),
		RunE:  handler.run,
	}
	cmd.Flags().StringVar(&handler.target, "target", handler.target, "override destination URL (scheme://host)")
	cmd.Flags().BoolVar(&handler.verbose, "verbose", handler.verbose, "print full response details (headers + body)")

	return cmd
}

func (c *replayCommand) run(cmd *cobra.Command, args []string) error {
	return runReplay(args[0], c.target, c.verbose)
}

type inspectCommand struct {
	body   string
	noBody bool
}

func newInspectCommand() *cobra.Command {
	handler := &inspectCommand{}

	cmd := &cobra.Command{
		Use:   "inspect <file.gob>",
		Short: "Inspect a captured request",
		Args:  cobra.ExactArgs(1),
		RunE:  handler.run,
	}
	cmd.Flags().StringVar(&handler.body, "save-body", "", "save request body to file (omit filename for auto-detection)")
	cmd.Flags().Lookup("save-body").NoOptDefVal = "auto"
	cmd.Flags().BoolVar(&handler.noBody, "no-body", false, "hide request body from output")

	return cmd
}

func (c *inspectCommand) run(cmd *cobra.Command, args []string) error {
	return runInspect(args[0], c.body, c.noBody)
}

type versionCommand struct {
	version string
}

func newVersionCommand(version string) *cobra.Command {
	handler := &versionCommand{
		version: version,
	}

	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  cobra.NoArgs,
		RunE:  handler.run,
	}

	return cmd
}

func (c *versionCommand) run(cmd *cobra.Command, args []string) error {
	fmt.Println("snago", c.version)
	return nil
}
