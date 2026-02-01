package cmd

import (
	"fmt"
	"os"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	cfgFile  string
	logLevel string
	log      = logrus.New()
)

var rootCmd = &cobra.Command{
	Use:   "mcp",
	Short: "ethpandaops MCP server for Ethereum network analytics",
	Long: `An MCP (Model Context Protocol) server that provides AI assistants with
Ethereum network analytics capabilities including ClickHouse blockchain data,
Prometheus metrics, Loki logs, and sandboxed Python execution.`,
	PersistentPreRunE: func(_ *cobra.Command, _ []string) error {
		level, err := logrus.ParseLevel(logLevel)
		if err != nil {
			return err
		}

		log.SetLevel(level)
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})

		return nil
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		// Check for --validate flag
		if validateOnlyFlag {
			return validateConfig()
		}
		
		// If no subcommand specified, show help
		return cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: config.yaml or $CONFIG_PATH)")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level (debug, info, warn, error)")
	
	// Add --validate flag to root command (alternative way to validate)
	rootCmd.Flags().BoolVar(&validateOnlyFlag, "validate", false, "Validate config and exit (does not start server)")
}
