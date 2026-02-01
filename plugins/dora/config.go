package dora

import (
	"github.com/ethpandaops/mcp/pkg/validation"
)

// Config holds the Dora plugin configuration.
// Dora is enabled by default since it's a public service and
// requires no credentials.
type Config struct {
	// Enabled controls whether the Dora plugin is active.
	// Defaults to true.
	Enabled *bool `yaml:"enabled,omitempty"`
}

// Validate validates the Dora plugin configuration.
// Since Dora requires no credentials and uses sensible defaults,
// this always passes unless there's a structural error.
func (c *Config) Validate() error {
	// Dora doesn't require any configuration, so validation always passes
	return nil
}

// ApplyDefaults applies default values to the configuration.
// No defaults needed for Dora as it's controlled by IsEnabled().
func (c *Config) ApplyDefaults() {
	// Nothing to apply - Enabled defaults to true via IsEnabled()
}

// IsEnabled returns true if the plugin is enabled (default: true).
func (c *Config) IsEnabled() bool {
	if c.Enabled == nil {
		return true
	}

	return *c.Enabled
}

// SuggestFixes returns suggestions for common Dora configuration issues.
// Currently there are no known common misconfigurations for Dora.
func (c *Config) SuggestFixes() []validation.ValidationError {
	return nil
}
