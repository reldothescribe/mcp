package clickhouse

import (
	"fmt"
	"net/url"
	"time"

	"github.com/ethpandaops/mcp/pkg/validation"
)

// Config holds the ClickHouse plugin configuration.
type Config struct {
	Clusters        []ClusterConfig       `yaml:"clusters" validate:"dive"`
	SchemaDiscovery SchemaDiscoveryConfig `yaml:"schema_discovery"`
}

// Validate validates the ClickHouse plugin configuration.
func (c *Config) Validate() error {
	v := validation.New()
	
	if err := v.Struct(c); err != nil {
		return fmt.Errorf("clickhouse config validation failed: %w", err)
	}

	// Validate clusters
	if len(c.Clusters) == 0 {
		return validation.ValidationErrors{validation.ValidationError{
			Field:   "clusters",
			Message: "at least one ClickHouse cluster must be configured",
			Code:    "required",
			Suggestions: []string{
				"Add a cluster under clickhouse.clusters in your config",
				"Example:\n  clusters:\n    - name: my-cluster\n      host: localhost:8123\n      database: default\n      username: default\n      password: secret",
			},
		}}
	}

	names := make(map[string]struct{}, len(c.Clusters))
	var allErrors validation.ValidationErrors

	for i, cluster := range c.Clusters {
		prefix := fmt.Sprintf("clusters[%d]", i)
		
		// Check for duplicate names
		if cluster.Name != "" {
			if _, exists := names[cluster.Name]; exists {
				allErrors = append(allErrors, validation.ValidationError{
					Field:   fmt.Sprintf("%s.name", prefix),
					Value:   cluster.Name,
					Message: fmt.Sprintf("cluster name %q is duplicated", cluster.Name),
					Code:    "duplicate",
					Suggestions: []string{
						"Use unique names for each ClickHouse cluster",
						fmt.Sprintf("Consider renaming this cluster to '%s-2' or similar", cluster.Name),
					},
				})
			} else {
				names[cluster.Name] = struct{}{}
			}
		}

		// Validate required fields
		if cluster.Name == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.name", prefix),
				Message: "cluster name is required",
				Code:    "required",
				Suggestions: []string{
					"Add a name field to identify this cluster",
					"Example: name: xatu-mainnet",
				},
			})
		}

		if cluster.Host == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.host", prefix),
				Message: "cluster host is required",
				Code:    "required",
				Suggestions: []string{
					"Add the ClickHouse server address in host:port format",
					"Examples: localhost:8123, clickhouse.example.com:8443",
					"Default HTTP port is 8123, HTTPS is 8443",
				},
			})
		} else {
			// Validate host format
			if err := validateClickHouseHost(cluster.Host); err != nil {
				allErrors = append(allErrors, validation.ValidationError{
					Field:   fmt.Sprintf("%s.host", prefix),
					Value:   cluster.Host,
					Message: err.Error(),
					Code:    "invalid_host",
					Suggestions: []string{
						"Use format: hostname:port",
						"Examples: localhost:8123, clickhouse.example.com:8443",
					},
				})
			}
		}

		if cluster.Database == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.database", prefix),
				Message: "database name is required",
				Code:    "required",
				Suggestions: []string{
					"Add the default database name",
					"Common values: default, xatu, beaconchain_data",
				},
			})
		}

		if cluster.Username == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.username", prefix),
				Message: "username is required",
				Code:    "required",
				Suggestions: []string{
					"Add the ClickHouse username",
					"Common values: default, clickhouse, or your service account",
				},
			})
		}

		if cluster.Password == "" {
			allErrors = append(allErrors, validation.ValidationError{
				Field:   fmt.Sprintf("%s.password", prefix),
				Message: "password is required",
				Code:    "required",
				Suggestions: []string{
					"Add the ClickHouse password",
					"For development, you can use an empty string password if configured in ClickHouse",
					"Consider using environment variables: password: ${CLICKHOUSE_PASSWORD}",
				},
			})
		}
	}

	if len(allErrors) > 0 {
		return allErrors
	}

	return nil
}

// validateClickHouseHost validates the host is in proper format.
func validateClickHouseHost(host string) error {
	// Check if it's a valid URL
	if u, err := url.Parse(host); err == nil && u.Scheme != "" {
		// Already has scheme, that's fine for HTTP interface
		return nil
	}
	
	// Must be host:port format
	if !validation.IsValidHostPort(host) && !validation.IsValidURL(host) {
		return fmt.Errorf("host must be in host:port format or a valid URL")
	}
	
	return nil
}

// ApplyDefaults sets default values for the configuration.
func (c *Config) ApplyDefaults() {
	for i := range c.Clusters {
		if c.Clusters[i].Timeout == 0 {
			c.Clusters[i].Timeout = 120
		}
		if c.Clusters[i].Secure == nil {
			// Default to secure connections
			secure := true
			c.Clusters[i].Secure = &secure
		}
	}

	if c.SchemaDiscovery.RefreshInterval == 0 {
		c.SchemaDiscovery.RefreshInterval = 15 * time.Minute
	}
}

// ClusterConfig holds configuration for a ClickHouse cluster (HTTP/HTTPS only).
type ClusterConfig struct {
	// Name is the logical identifier for this cluster (required).
	Name string `yaml:"name" json:"name" validate:"required"`

	// Description provides context about this cluster for LLM consumption.
	Description string `yaml:"description,omitempty" json:"description,omitempty"`

	// Host is the ClickHouse server address in host:port format (required).
	Host string `yaml:"host" json:"host" validate:"required"`

	// Database is the default database to use (required).
	Database string `yaml:"database" json:"database" validate:"required"`

	// Username is the authentication username (required).
	Username string `yaml:"username" json:"username" validate:"required"`

	// Password is the authentication password (required).
	Password string `yaml:"password" json:"password" validate:"required"`

	// Secure enables TLS for the connection. Defaults to true.
	Secure *bool `yaml:"secure,omitempty" json:"secure,omitempty"`

	// SkipVerify disables TLS certificate verification. Defaults to false.
	SkipVerify bool `yaml:"skip_verify,omitempty" json:"skip_verify,omitempty"`

	// Timeout is the query timeout in seconds. Defaults to 120.
	Timeout int `yaml:"timeout,omitempty" json:"timeout,omitempty" validate:"omitempty,gte=1,lte=3600"`
}

// IsSecure returns whether TLS is enabled (defaults to true).
func (c *ClusterConfig) IsSecure() bool {
	if c.Secure == nil {
		return true
	}

	return *c.Secure
}

// SchemaDiscoveryConfig holds configuration for ClickHouse schema discovery.
type SchemaDiscoveryConfig struct {
	// Enabled controls whether schema discovery is active. Defaults to true if datasources are configured.
	Enabled *bool `yaml:"enabled,omitempty"`

	// RefreshInterval is the duration between schema refresh cycles. Defaults to 15 minutes.
	RefreshInterval time.Duration `yaml:"refresh_interval,omitempty" validate:"omitempty,gt=0"`

	// Datasources lists the ClickHouse datasources to discover schemas from.
	// Each entry references a proxy-exposed datasource by name.
	// If empty, all proxy datasources are used.
	Datasources []SchemaDiscoveryDatasource `yaml:"datasources" validate:"dive"`
}

// IsEnabled returns whether schema discovery is enabled.
// Defaults to true if at least one datasource is configured.
func (c *SchemaDiscoveryConfig) IsEnabled() bool {
	if c.Enabled != nil {
		return *c.Enabled
	}

	return len(c.Datasources) > 0
}

// SchemaDiscoveryDatasource maps a proxy datasource name to a logical cluster name for schema discovery.
type SchemaDiscoveryDatasource struct {
	// Name references a ClickHouse datasource by its proxy name.
	Name string `yaml:"name" validate:"required"`

	// Cluster is the logical cluster name used in schema resources (e.g., "xatu", "xatu-cbt").
	// Defaults to Name when empty.
	Cluster string `yaml:"cluster"`
}
