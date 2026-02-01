package loki

import (
	"fmt"
	"strings"

	"github.com/ethpandaops/mcp/pkg/validation"
)

// Config holds the Loki plugin configuration.
type Config struct {
	Instances []InstanceConfig `yaml:"instances" validate:"dive"`
}

// InstanceConfig holds configuration for a Loki instance.
type InstanceConfig struct {
	Name        string `yaml:"name" json:"name" validate:"required"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	URL         string `yaml:"url" json:"url" validate:"required,url"`
	Username    string `yaml:"username,omitempty" json:"username,omitempty"`
	Password    string `yaml:"password,omitempty" json:"password,omitempty"`
	SkipVerify  bool   `yaml:"skip_verify,omitempty" json:"skip_verify,omitempty"`
	Timeout     int    `yaml:"timeout,omitempty" json:"timeout,omitempty" validate:"omitempty,gte=1,lte=3600"`
}

// Validate validates the Loki plugin configuration.
func (c *Config) Validate() error {
	if len(c.Instances) == 0 {
		return validation.ValidationErrors{validation.ValidationError{
			Field:   "instances",
			Message: "at least one Loki instance must be configured",
			Code:    "required",
			Suggestions: []string{
				"Add an instance under loki.instances in your config",
				"Example:\n  instances:\n    - name: mainnet-logs\n      url: https://loki.example.com",
			},
		}}
	}

	names := make(map[string]struct{}, len(c.Instances))
	var allErrors validation.ValidationErrors

	for i, inst := range c.Instances {
		prefix := fmt.Sprintf("instances[%d]", i)

		// Check for duplicate names
		if inst.Name != "" {
			if _, exists := names[inst.Name]; exists {
				allErrors = append(allErrors, validation.ValidationError{
					Field:   fmt.Sprintf("%s.name", prefix),
					Value:   inst.Name,
					Message: fmt.Sprintf("instance name %q is duplicated", inst.Name),
					Code:    "duplicate",
					Suggestions: []string{
						"Use unique names for each Loki instance",
						fmt.Sprintf("Consider renaming this instance to '%s-2' or similar", inst.Name),
					},
				})
			} else {
				names[inst.Name] = struct{}{}
			}
		}

		// Validate name
		if inst.Name == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.name", prefix),
				Message: "instance name is required",
				Code:    "required",
				Suggestions: []string{
					"Add a name to identify this Loki instance",
					"Example: name: mainnet-logs",
				},
			})
		}

		// Validate URL
		if inst.URL == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.url", prefix),
				Message: "instance URL is required",
				Code:    "required",
				Suggestions: []string{
					"Add the Loki server URL",
					"Examples: http://localhost:3100, https://loki.example.com",
					"The URL should include the scheme (http:// or https://)",
				},
			})
		} else if !validation.IsValidURL(inst.URL) {
			suggestions := []string{
				"Ensure the URL includes the scheme: http:// or https://",
				"Examples: http://localhost:3100, https://loki.example.com",
			}

			// Provide specific suggestions based on the URL
			if !strings.HasPrefix(inst.URL, "http://") && !strings.HasPrefix(inst.URL, "https://") {
				suggestions = append(suggestions, fmt.Sprintf("Try 'http://%s' or 'https://%s'", inst.URL, inst.URL))
			}

			allErrors = append(allErrors, validation.ValidationError{
				Field:       fmt.Sprintf("%s.url", prefix),
				Value:       inst.URL,
				Message:     "instance URL must be a valid URL",
				Code:        "invalid_url",
				Suggestions: suggestions,
			})
		}
	}

	if len(allErrors) > 0 {
		return allErrors
	}

	return nil
}

// ApplyDefaults applies default values to the configuration.
func (c *Config) ApplyDefaults() {
	for i := range c.Instances {
		if c.Instances[i].Timeout == 0 {
			c.Instances[i].Timeout = 60
		}
	}
}
