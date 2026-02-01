package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/ethpandaops/mcp/pkg/config"
	"github.com/ethpandaops/mcp/pkg/validation"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the MCP server configuration without starting the server",
	Long: `Validate the MCP server configuration file and report any errors or warnings.

This command checks:
- Required fields are present
- URLs are valid and properly formatted
- Plugin configurations are valid
- Common misconfigurations and security issues

Exit codes:
  0 - Configuration is valid (warnings may be present)
  1 - Configuration has errors

Examples:
  # Validate default config.yaml
  mcp validate

  # Validate a specific config file
  mcp validate --config /path/to/config.yaml

  # Validate with detailed output
  mcp validate --log-level debug`,
	RunE: runValidate,
}

var validateOnlyFlag bool

func init() {
	rootCmd.AddCommand(validateCmd)
	
	// Add --validate flag to root command (alternative way to validate)
	rootCmd.Flags().BoolVar(&validateOnlyFlag, "validate", false, "Validate config and exit (does not start server)")
}

func runValidate(_ *cobra.Command, _ []string) error {
	return validateConfig()
}

func validateConfig() error {
	cfgPath := cfgFile
	if cfgPath == "" {
		cfgPath = os.Getenv("CONFIG_PATH")
		if cfgPath == "" {
			cfgPath = "config.yaml"
		}
	}

	// Print header
	fmt.Println()
	fmt.Println(color.New(color.Bold, color.FgCyan).Sprint("🔍 MCP Configuration Validator"))
	fmt.Println()
	
	// Check if config file exists
	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		fmt.Println(color.RedString("✗ Configuration file not found:"), cfgPath)
		fmt.Println()
		fmt.Println("Did you mean:")
		fmt.Println("  - Create a config.yaml file in the current directory")
		fmt.Println("  - Set CONFIG_PATH environment variable")
		fmt.Println("  - Use --config to specify the path: mcp validate --config /path/to/config.yaml")
		fmt.Println()
		os.Exit(1)
	}

	fmt.Println(color.WhiteString("📄 Configuration file:"), color.CyanString(cfgPath))
	fmt.Println()

	// Load and validate configuration
	result := config.LoadWithResult(cfgPath)

	// Print errors
	if len(result.Errors) > 0 {
		fmt.Println(color.New(color.Bold, color.FgRed).Sprint("❌ Validation Errors:"))
		fmt.Println()
		
		for i, err := range result.Errors {
			fmt.Printf("  %s Error %d\n", color.RedString("▸"), i+1)
			
			// Try to get structured validation errors
			if verrs, ok := config.GetValidationErrors(err); ok {
				for _, verr := range verrs {
					printValidationError(verr)
				}
			} else {
				// Generic error
				fmt.Println(color.RedString("    " + err.Error()))
			}
			fmt.Println()
		}
		
		fmt.Println(color.RedString("✗ Configuration is invalid. Please fix the errors above."))
		fmt.Println()
		os.Exit(1)
	}

	// Print warnings
	if len(result.Warnings) > 0 {
		fmt.Println(color.New(color.Bold, color.FgYellow).Sprint("⚠️  Warnings:"))
		fmt.Println()
		for _, warning := range result.Warnings {
			fmt.Printf("  %s %s\n", color.YellowString("•"), warning)
		}
		fmt.Println()
	}

	// Print success
	if result.Config != nil {
		fmt.Println(color.GreenString("✓ Configuration is valid!"))
		fmt.Println()
		
		// Print summary
		printConfigSummary(result.Config)
	}

	return nil
}

func printValidationError(verr validation.ValidationError) {
	fmt.Printf("    %s %s\n", color.RedString("Field:"), color.YellowString(verr.Field))
	fmt.Printf("    %s %s\n", color.RedString("Issue:"), verr.Message)
	
	if verr.Value != nil {
		fmt.Printf("    %s %v\n", color.RedString("Value:"), verr.Value)
	}
	
	if len(verr.Suggestions) > 0 {
		fmt.Println()
		fmt.Println(color.CyanString("    💡 Suggestions:"))
		for _, suggestion := range verr.Suggestions {
			lines := splitLines(suggestion, 70)
			for j, line := range lines {
				if j == 0 {
					fmt.Printf("       • %s\n", line)
				} else {
					fmt.Printf("         %s\n", line)
				}
			}
		}
	}
}

func printConfigSummary(cfg *config.Config) {
	fmt.Println(color.New(color.Bold).Sprint("📋 Configuration Summary:"))
	fmt.Println()
	
	// Server
	fmt.Printf("  %s Server: %s:%d (%s)\n", 
		color.BlueString("▸"),
		cfg.Server.Host, 
		cfg.Server.Port,
		cfg.Server.Transport)
	
	// Proxy
	fmt.Printf("  %s Proxy: %s\n", 
		color.BlueString("▸"),
		cfg.Proxy.URL)
	
	// Sandbox
	fmt.Printf("  %s Sandbox: image=%s, timeout=%ds\n", 
		color.BlueString("▸"),
		cfg.Sandbox.Image,
		cfg.Sandbox.Timeout)
	
	// Auth
	authStatus := "disabled"
	if cfg.Auth.Enabled {
		authStatus = "enabled"
		if cfg.Auth.GitHub != nil {
			authStatus += " (GitHub OAuth)"
		}
	}
	fmt.Printf("  %s Auth: %s\n", 
		color.BlueString("▸"),
		authStatus)
	
	// Plugins
	if len(cfg.Plugins) > 0 {
		fmt.Printf("  %s Plugins configured: %d\n", 
			color.BlueString("▸"),
			len(cfg.Plugins))
		for name := range cfg.Plugins {
			fmt.Printf("    • %s\n", name)
		}
	}
	
	fmt.Println()
}

func splitLines(text string, maxLen int) []string {
	if len(text) <= maxLen {
		return []string{text}
	}
	
	var lines []string
	words := strings.Fields(text)
	var currentLine string
	
	for _, word := range words {
		if len(currentLine)+len(word)+1 > maxLen {
			if currentLine != "" {
				lines = append(lines, currentLine)
			}
			currentLine = word
		} else {
			if currentLine != "" {
				currentLine += " "
			}
			currentLine += word
		}
	}
	
	if currentLine != "" {
		lines = append(lines, currentLine)
	}
	
	return lines
}
