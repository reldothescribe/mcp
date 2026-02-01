package clickhouse

import (
	"testing"

	"github.com/ethpandaops/mcp/pkg/validation"
	"github.com/stretchr/testify/assert"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test-cluster",
						Host:     "localhost:8123",
						Database: "default",
						Username: "default",
						Password: "secret",
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "empty clusters",
			config:  Config{Clusters: []ClusterConfig{}},
			wantErr: true,
			errMsg:  "clusters",
		},
		{
			name: "missing name",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Host:     "localhost:8123",
						Database: "default",
						Username: "default",
						Password: "secret",
					},
				},
			},
			wantErr: true,
			errMsg:  "name",
		},
		{
			name: "missing host",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test",
						Database: "default",
						Username: "default",
						Password: "secret",
					},
				},
			},
			wantErr: true,
			errMsg:  "host",
		},
		{
			name: "missing database",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test",
						Host:     "localhost:8123",
						Username: "default",
						Password: "secret",
					},
				},
			},
			wantErr: true,
			errMsg:  "database",
		},
		{
			name: "missing username",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test",
						Host:     "localhost:8123",
						Database: "default",
						Password: "secret",
					},
				},
			},
			wantErr: true,
			errMsg:  "username",
		},
		{
			name: "missing password",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test",
						Host:     "localhost:8123",
						Database: "default",
						Username: "default",
					},
				},
			},
			wantErr: true,
			errMsg:  "password",
		},
		{
			name: "duplicate names",
			config: Config{
				Clusters: []ClusterConfig{
					{
						Name:     "test",
						Host:     "localhost:8123",
						Database: "default",
						Username: "default",
						Password: "secret",
					},
					{
						Name:     "test",
						Host:     "localhost:8124",
						Database: "default",
						Username: "default",
						Password: "secret",
					},
				},
			},
			wantErr: true,
			errMsg:  "duplicate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				if verrs, ok := err.(validation.ValidationErrors); ok {
					found := false
					for _, verr := range verrs {
						if verr.Field == tt.errMsg || verr.Code == tt.errMsg {
							found = true
							break
						}
					}
					assert.True(t, found, "Expected error containing %s", tt.errMsg)
				} else {
					assert.Contains(t, err.Error(), tt.errMsg)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConfig_ApplyDefaults(t *testing.T) {
	cfg := Config{
		Clusters: []ClusterConfig{
			{
				Name:     "test",
				Host:     "localhost:8123",
				Database: "default",
				Username: "default",
				Password: "secret",
			},
		},
	}

	cfg.ApplyDefaults()

	assert.Equal(t, 120, cfg.Clusters[0].Timeout)
	assert.NotNil(t, cfg.Clusters[0].Secure)
	assert.True(t, *cfg.Clusters[0].Secure)
}

func TestClusterConfig_IsSecure(t *testing.T) {
	tests := []struct {
		name     string
		secure   *bool
		expected bool
	}{
		{
			name:     "nil defaults to true",
			secure:   nil,
			expected: true,
		},
		{
			name:     "explicitly false",
			secure:   boolPtr(false),
			expected: false,
		},
		{
			name:     "explicitly true",
			secure:   boolPtr(true),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := ClusterConfig{
				Secure: tt.secure,
			}
			assert.Equal(t, tt.expected, cfg.IsSecure())
		})
	}
}

func boolPtr(b bool) *bool {
	return &b
}

func TestSchemaDiscoveryConfig_IsEnabled(t *testing.T) {
	tests := []struct {
		name       string
		enabled    *bool
		datasources []SchemaDiscoveryDatasource
		expected   bool
	}{
		{
			name:       "explicitly enabled",
			enabled:    boolPtr(true),
			datasources: []SchemaDiscoveryDatasource{},
			expected:   true,
		},
		{
			name:       "explicitly disabled",
			enabled:    boolPtr(false),
			datasources: []SchemaDiscoveryDatasource{{Name: "test"}},
			expected:   false,
		},
		{
			name:       "nil with datasources defaults to true",
			enabled:    nil,
			datasources: []SchemaDiscoveryDatasource{{Name: "test"}},
			expected:   true,
		},
		{
			name:       "nil without datasources defaults to false",
			enabled:    nil,
			datasources: []SchemaDiscoveryDatasource{},
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := SchemaDiscoveryConfig{
				Enabled:     tt.enabled,
				Datasources: tt.datasources,
			}
			assert.Equal(t, tt.expected, cfg.IsEnabled())
		})
	}
}

func TestValidateClickHouseHost(t *testing.T) {
	tests := []struct {
		name    string
		host    string
		wantErr bool
	}{
		{
			name:    "valid host:port",
			host:    "localhost:8123",
			wantErr: false,
		},
		{
			name:    "valid URL with scheme",
			host:    "http://localhost:8123",
			wantErr: false,
		},
		{
			name:    "valid HTTPS URL",
			host:    "https://clickhouse.example.com:8443",
			wantErr: false,
		},
		{
			name:    "invalid format",
			host:    "not-valid",
			wantErr: true,
		},
		{
			name:    "just hostname",
			host:    "localhost",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClickHouseHost(tt.host)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
