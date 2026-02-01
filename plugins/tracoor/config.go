package tracoor

// Config holds the Tracoor plugin configuration.
// Tracoor is enabled by default since it's a public service and
// requires no credentials.
type Config struct {
	// Enabled controls whether the Tracoor plugin is active.
	// Defaults to true.
	Enabled *bool `yaml:"enabled,omitempty"`
}

// IsEnabled returns true if the plugin is enabled (default: true).
func (c *Config) IsEnabled() bool {
	if c.Enabled == nil {
		return true
	}

	return *c.Enabled
}
