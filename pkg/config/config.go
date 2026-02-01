// Package config provides configuration loading for the MCP server.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"gopkg.in/yaml.v3"

	"github.com/ethpandaops/mcp/pkg/validation"
)

// Config is the main configuration structure.
type Config struct {
	Server         ServerConfig         `yaml:"server" validate:"required"`
	Plugins        map[string]yaml.Node `yaml:"plugins"`
	Auth           AuthConfig           `yaml:"auth" validate:"required"`
	Sandbox        SandboxConfig        `yaml:"sandbox" validate:"required"`
	Proxy          ProxyConfig          `yaml:"proxy" validate:"required"`
	Storage        *StorageConfig       `yaml:"storage,omitempty"`
	Observability  ObservabilityConfig  `yaml:"observability"`
	SemanticSearch SemanticSearchConfig `yaml:"semantic_search"`
}

// AuthConfig holds authentication configuration.
type AuthConfig struct {
	Enabled     bool          `yaml:"enabled"`
	GitHub      *GitHubConfig `yaml:"github,omitempty" validate:"omitempty"`
	AllowedOrgs []string      `yaml:"allowed_orgs,omitempty"`
	Tokens      TokensConfig  `yaml:"tokens" validate:"required"`
}

// GitHubConfig holds GitHub OAuth configuration.
type GitHubConfig struct {
	ClientID     string `yaml:"client_id" validate:"required_with=ClientSecret"`
	ClientSecret string `yaml:"client_secret" validate:"required_with=ClientID"`
}

// TokensConfig holds JWT token configuration.
type TokensConfig struct {
	SecretKey string `yaml:"secret_key" validate:"required_if=Enabled true"`
}

// ServerConfig holds server-specific configuration.
type ServerConfig struct {
	Host      string `yaml:"host" validate:"omitempty,hostname|ip"`
	Port      int    `yaml:"port" validate:"omitempty,gte=1,lte=65535"`
	BaseURL   string `yaml:"base_url" validate:"omitempty,url"`
	Transport string `yaml:"transport" validate:"omitempty,oneof=stdio sse streamable-http"`
}

// SemanticSearchConfig holds configuration for semantic example search.
type SemanticSearchConfig struct {
	// ModelPath is the path to the GGUF embedding model file (required).
	ModelPath string `yaml:"model_path,omitempty"`

	// GPULayers is the number of layers to offload to GPU (0 = CPU only).
	GPULayers int `yaml:"gpu_layers,omitempty" validate:"omitempty,gte=0"`
}

// SandboxConfig holds sandbox execution configuration.
type SandboxConfig struct {
	Backend        string               `yaml:"backend" validate:"omitempty,oneof=docker kubernetes"`
	Image          string               `yaml:"image" validate:"required"`
	Timeout        int                  `yaml:"timeout" validate:"omitempty,gte=1,lte=600"`
	MemoryLimit    string               `yaml:"memory_limit" validate:"omitempty,memory"`
	CPULimit       float64              `yaml:"cpu_limit" validate:"omitempty,gt=0,lte=32"`
	Network        string               `yaml:"network"`
	HostSharedPath string               `yaml:"host_shared_path,omitempty"`
	Sessions       SessionConfig        `yaml:"sessions" validate:"required"`
	Logging        SandboxLoggingConfig `yaml:"logging"`
}

// SandboxLoggingConfig holds logging configuration for sandbox executions.
type SandboxLoggingConfig struct {
	// LogCode logs the full Python code submitted to execute_python.
	// Disabled by default as code may contain sensitive data.
	LogCode bool `yaml:"log_code"`

	// LogOutput logs stdout and stderr from execution.
	// Disabled by default as output may be large or contain sensitive data.
	LogOutput bool `yaml:"log_output"`
}

// SessionConfig holds configuration for persistent sandbox sessions.
type SessionConfig struct {
	// Enabled controls whether session support is available. Defaults to true.
	Enabled *bool `yaml:"enabled,omitempty"`
	// TTL is the duration after which an idle session is destroyed (since last use).
	TTL time.Duration `yaml:"ttl" validate:"omitempty,gt=0"`
	// MaxDuration is the maximum lifetime of a session regardless of activity.
	MaxDuration time.Duration `yaml:"max_duration" validate:"omitempty,gt=0"`
	// MaxSessions is the maximum number of concurrent sessions allowed.
	MaxSessions int `yaml:"max_sessions" validate:"omitempty,gte=1,lte=1000"`
}

// IsEnabled returns whether sessions are enabled (defaults to true).
func (c *SessionConfig) IsEnabled() bool {
	if c.Enabled == nil {
		return true // Default to enabled
	}

	return *c.Enabled
}

// StorageConfig holds S3 storage configuration.
type StorageConfig struct {
	Endpoint        string `yaml:"endpoint" validate:"required"`
	AccessKey       string `yaml:"access_key" validate:"required"`
	SecretKey       string `yaml:"secret_key" validate:"required"`
	Bucket          string `yaml:"bucket" validate:"required"`
	Region          string `yaml:"region" validate:"required"`
	PublicURLPrefix string `yaml:"public_url_prefix,omitempty" validate:"omitempty,url"`
}

// ObservabilityConfig holds observability configuration.
type ObservabilityConfig struct {
	MetricsEnabled bool `yaml:"metrics_enabled"`
	MetricsPort    int  `yaml:"metrics_port" validate:"omitempty,gte=1,lte=65535"`
}

// ProxyConfig holds proxy connection configuration.
// The MCP server always connects to a proxy server (local or remote) via this config.
// Sandbox containers never receive credentials directly.
type ProxyConfig struct {
	// URL is the base URL of the proxy server (e.g., http://localhost:18081).
	// Required - the proxy must be running separately.
	URL string `yaml:"url" validate:"required,url"`

	// Auth configures authentication for the proxy.
	// Optional - if not set, the proxy must allow unauthenticated access.
	Auth *ProxyAuthConfig `yaml:"auth,omitempty"`
}

// ProxyAuthConfig configures authentication for the proxy.
type ProxyAuthConfig struct {
	// IssuerURL is the OIDC issuer URL for JWT authentication.
	IssuerURL string `yaml:"issuer_url" validate:"omitempty,url"`

	// ClientID is the OAuth client ID for authentication.
	ClientID string `yaml:"client_id" validate:"required_with=IssuerURL"`
}

// LoadResult contains the result of loading and validating a configuration.
type LoadResult struct {
	Config   *Config
	Warnings []string
	Errors   []error
}

// Load loads configuration from a YAML file with environment variable substitution.
func Load(path string) (*Config, error) {
	result := LoadWithResult(path)
	if len(result.Errors) > 0 {
		return nil, result.Errors[0]
	}
	return result.Config, nil
}

// LoadWithResult loads configuration and returns detailed result including warnings.
func LoadWithResult(path string) *LoadResult {
	result := &LoadResult{
		Warnings: make([]string, 0),
		Errors:   make([]error, 0),
	}

	if path == "" {
		path = os.Getenv("CONFIG_PATH")
		if path == "" {
			path = "config.yaml"
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Errorf("reading config file %s: %w", path, err))
		return result
	}

	// Substitute environment variables
	substituted, err := substituteEnvVars(string(data))
	if err != nil {
		result.Errors = append(result.Errors, fmt.Errorf("substituting env vars: %w", err))
		return result
	}

	var cfg Config
	if err := yaml.Unmarshal([]byte(substituted), &cfg); err != nil {
		result.Errors = append(result.Errors, fmt.Errorf("parsing config: %w", err))
		return result
	}

	// Apply defaults
	applyDefaults(&cfg)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		result.Errors = append(result.Errors, err)
		return result
	}

	// Check for common misconfigurations
	warnings := checkCommonMisconfigurations(&cfg)
	result.Warnings = append(result.Warnings, warnings...)

	result.Config = &cfg
	return result
}

// envVarWithDefaultPattern matches ${VAR_NAME:-default} patterns.
var envVarWithDefaultPattern = regexp.MustCompile(`\$\{([^}:]+)(?::-([^}]*))?\}`)

// substituteEnvVars replaces ${VAR_NAME} and ${VAR_NAME:-default} patterns with environment variable values.
// Lines that are comments (starting with #) are skipped.
// Missing environment variables without defaults are replaced with empty strings (lenient mode).
func substituteEnvVars(content string) (string, error) {
	lines := strings.Split(content, "\n")

	for i, line := range lines {
		// Skip lines that are YAML comments.
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}

		lines[i] = envVarWithDefaultPattern.ReplaceAllStringFunc(line, func(match string) string {
			parts := envVarWithDefaultPattern.FindStringSubmatch(match)
			varName := parts[1]
			defaultVal := ""
			if len(parts) > 2 {
				defaultVal = parts[2]
			}

			value := os.Getenv(varName)
			if value == "" {
				return defaultVal // Use default or empty string
			}

			return value
		})
	}

	return strings.Join(lines, "\n"), nil
}

// applyDefaults sets default values for configuration fields.
func applyDefaults(cfg *Config) {
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 2480
	}

	if cfg.Server.Transport == "" {
		cfg.Server.Transport = "stdio"
	}

	if cfg.Sandbox.Backend == "" {
		cfg.Sandbox.Backend = "docker"
	}

	if cfg.Sandbox.Timeout == 0 {
		cfg.Sandbox.Timeout = 60
	}

	if cfg.Sandbox.MemoryLimit == "" {
		cfg.Sandbox.MemoryLimit = "2g"
	}

	if cfg.Sandbox.CPULimit == 0 {
		cfg.Sandbox.CPULimit = 1.0
	}

	// Session defaults.
	if cfg.Sandbox.Sessions.TTL == 0 {
		cfg.Sandbox.Sessions.TTL = 30 * time.Minute
	}

	if cfg.Sandbox.Sessions.MaxDuration == 0 {
		cfg.Sandbox.Sessions.MaxDuration = 4 * time.Hour
	}

	if cfg.Sandbox.Sessions.MaxSessions == 0 {
		cfg.Sandbox.Sessions.MaxSessions = 10
	}

	if cfg.Observability.MetricsPort == 0 {
		cfg.Observability.MetricsPort = 2490
	}

	// Proxy defaults.
	if cfg.Proxy.URL == "" {
		cfg.Proxy.URL = "http://localhost:18081"
	}

	// Semantic search defaults.
	if cfg.SemanticSearch.ModelPath == "" {
		// Prefer local dev path if present, otherwise fall back to container path.
		localPath := "models/MiniLM-L6-v2.Q8_0.gguf"
		containerPath := "/usr/share/mcp/MiniLM-L6-v2.Q8_0.gguf"

		switch {
		case fileExists(localPath):
			cfg.SemanticSearch.ModelPath = localPath
		case fileExists(containerPath):
			cfg.SemanticSearch.ModelPath = containerPath
		default:
			cfg.SemanticSearch.ModelPath = localPath
		}
	}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// MaxSandboxTimeout is the maximum allowed sandbox timeout in seconds.
const MaxSandboxTimeout = 600

// Validate validates the configuration with detailed error messages.
func (c *Config) Validate() error {
	v := validation.New()
	
	if err := v.Struct(c); err != nil {
		return err
	}

	// Additional custom validation
	var allErrors validation.ValidationErrors
	
	// Validate sandbox.image is not empty
	if c.Sandbox.Image == "" {
		allErrors = append(allErrors, validation.ValidationError{
			Field:   "sandbox.image",
			Message: "sandbox.image is required",
			Code:    "required",
			Suggestions: []string{
				"Add sandbox.image to your configuration (e.g., 'ethpandaops/mcp-sandbox:latest')",
				"Set the MCP_SANDBOX_IMAGE environment variable",
			},
		})
	}

	// Validate proxy URL
	if c.Proxy.URL != "" {
		if err := validateProxyURL(c.Proxy.URL); err != nil {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   "proxy.url",
				Value:   c.Proxy.URL,
				Message: err.Error(),
				Code:    "invalid_url",
				Suggestions: []string{
					"Ensure the URL includes the scheme: http:// or https://",
					"Example: http://localhost:18081",
					"Check for typos in the hostname or port",
				},
			})
		}
	}

	// Validate storage configuration if provided
	if c.Storage != nil {
		if err := validateStorageConfig(c.Storage); err != nil {
			if verrs, ok := err.(validation.ValidationErrors); ok {
				allErrors = append(allErrors, verrs...)
			} else {
				return err
			}
		}
	}

	// Validate GitHub OAuth config
	if c.Auth.GitHub != nil {
		if (c.Auth.GitHub.ClientID != "" && c.Auth.GitHub.ClientSecret == "") ||
			(c.Auth.GitHub.ClientID == "" && c.Auth.GitHub.ClientSecret != "") {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   "auth.github",
				Message: "both client_id and client_secret must be provided for GitHub OAuth",
				Code:    "incomplete_oauth",
				Suggestions: []string{
					"Provide both auth.github.client_id and auth.github.client_secret",
					"Or remove both to disable GitHub OAuth",
				},
			})
		}
	}

	// Validate proxy auth config
	if c.Proxy.Auth != nil {
		if c.Proxy.Auth.IssuerURL != "" && c.Proxy.Auth.ClientID == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   "proxy.auth.client_id",
				Message: "client_id is required when issuer_url is set",
				Code:    "required_with",
				Suggestions: []string{
					"Add proxy.auth.client_id for OIDC authentication",
					"Or remove proxy.auth.issuer_url to disable proxy authentication",
				},
			})
		}
	}

	if len(allErrors) > 0 {
		return allErrors
	}

	return nil
}

// validateProxyURL validates the proxy URL.
func validateProxyURL(urlStr string) error {
	u, err := url.Parse(urlStr)
	if err != nil {
		return fmt.Errorf("invalid URL format: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https, got: %s", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("URL must include a host")
	}
	return nil
}

// validateStorageConfig validates storage configuration.
func validateStorageConfig(s *StorageConfig) error {
	v := validation.New()
	return v.Struct(s)
}

// checkCommonMisconfigurations checks for common misconfigurations and returns warnings.
func checkCommonMisconfigurations(c *Config) []string {
	var warnings []string

	// Check for localhost in production-like environments
	if strings.Contains(c.Proxy.URL, "localhost") || strings.Contains(c.Proxy.URL, "127.0.0.1") {
		warnings = append(warnings, "Proxy URL uses localhost - ensure the proxy is running locally or update for production use")
	}

	// Check for missing authentication in production
	if !c.Auth.Enabled && c.Proxy.Auth == nil {
		warnings = append(warnings, "Authentication is disabled - consider enabling auth for production deployments")
	}

	// Check for default/weak JWT secret
	if c.Auth.Tokens.SecretKey != "" && len(c.Auth.Tokens.SecretKey) < 32 {
		warnings = append(warnings, "JWT secret key is less than 32 characters - use a stronger secret for production")
	}

	// Check for http:// in production-like proxy URLs
	if strings.HasPrefix(c.Proxy.URL, "http://") && !strings.Contains(c.Proxy.URL, "localhost") {
		warnings = append(warnings, "Proxy URL uses HTTP without TLS - consider using HTTPS for production")
	}

	// Check sandbox timeout
	if c.Sandbox.Timeout > 300 {
		warnings = append(warnings, fmt.Sprintf("Sandbox timeout is %d seconds (5+ minutes) - this may impact resource availability", c.Sandbox.Timeout))
	}

	// Check for likely placeholder credentials
	if c.Storage != nil {
		if strings.Contains(strings.ToLower(c.Storage.AccessKey), "placeholder") ||
			strings.Contains(strings.ToLower(c.Storage.AccessKey), "example") {
			warnings = append(warnings, "Storage access_key appears to be a placeholder - update with real credentials")
		}
	}

	return warnings
}

// PluginConfigYAML returns the raw YAML bytes for a given plugin name.
// Returns nil if the plugin is not configured.
func (c *Config) PluginConfigYAML(name string) ([]byte, error) {
	node, ok := c.Plugins[name]
	if !ok {
		return nil, nil
	}

	data, err := yaml.Marshal(&node)
	if err != nil {
		return nil, fmt.Errorf("marshaling plugin %q config: %w", name, err)
	}

	return data, nil
}

// GetValidationErrors extracts ValidationErrors from an error if present.
func GetValidationErrors(err error) (validation.ValidationErrors, bool) {
	if verrs, ok := err.(validation.ValidationErrors); ok {
		return verrs, true
	}
	return nil, false
}
