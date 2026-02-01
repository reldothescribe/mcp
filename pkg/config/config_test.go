package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ethpandaops/mcp/pkg/validation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadWithResult_ValidConfig(t *testing.T) {
	// Create a temporary config file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  host: 0.0.0.0
  port: 2480
  transport: stdio

sandbox:
  image: ethpandaops/mcp-sandbox:latest
  timeout: 60

proxy:
  url: http://localhost:18081

auth:
  enabled: false
  tokens:
    secret_key: test-secret-key-for-testing-only
`

	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	result := LoadWithResult(configPath)
	
	assert.Empty(t, result.Errors, "Expected no errors for valid config")
	assert.NotNil(t, result.Config, "Expected config to be loaded")
	assert.Equal(t, "0.0.0.0", result.Config.Server.Host)
	assert.Equal(t, 2480, result.Config.Server.Port)
	assert.Equal(t, "stdio", result.Config.Server.Transport)
	assert.Equal(t, "ethpandaops/mcp-sandbox:latest", result.Config.Sandbox.Image)
	assert.Equal(t, "http://localhost:18081", result.Config.Proxy.URL)
}

func TestLoadWithResult_MissingFile(t *testing.T) {
	result := LoadWithResult("/nonexistent/path/config.yaml")
	
	assert.NotEmpty(t, result.Errors, "Expected errors for missing file")
	assert.Nil(t, result.Config, "Expected no config for missing file")
}

func TestLoadWithResult_InvalidURL(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  host: 0.0.0.0
  port: 2480

sandbox:
  image: ethpandaops/mcp-sandbox:latest

proxy:
  url: not-a-valid-url

auth:
  tokens:
    secret_key: test-secret
`

	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	result := LoadWithResult(configPath)
	
	assert.NotEmpty(t, result.Errors, "Expected errors for invalid URL")
	
	// Check for validation error
	if len(result.Errors) > 0 {
		if verrs, ok := GetValidationErrors(result.Errors[0]); ok {
			assert.True(t, len(verrs) > 0, "Expected validation errors")
		}
	}
}

func TestLoadWithResult_MissingRequiredField(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  host: 0.0.0.0
  port: 2480

sandbox:
  image: ""

proxy:
  url: http://localhost:18081

auth:
  tokens:
    secret_key: test-secret
`

	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	result := LoadWithResult(configPath)
	
	assert.NotEmpty(t, result.Errors, "Expected errors for missing sandbox.image")
}

func TestLoadWithResult_InvalidPort(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	configContent := `
server:
  host: 0.0.0.0
  port: 99999

sandbox:
  image: ethpandaops/mcp-sandbox:latest

proxy:
  url: http://localhost:18081

auth:
  tokens:
    secret_key: test-secret
`

	err := os.WriteFile(configPath, []byte(configContent), 0644)
	require.NoError(t, err)

	result := LoadWithResult(configPath)
	
	assert.NotEmpty(t, result.Errors, "Expected errors for invalid port")
}

func TestApplyDefaults(t *testing.T) {
	cfg := &Config{}
	applyDefaults(cfg)

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 2480, cfg.Server.Port)
	assert.Equal(t, "stdio", cfg.Server.Transport)
	assert.Equal(t, "docker", cfg.Sandbox.Backend)
	assert.Equal(t, 60, cfg.Sandbox.Timeout)
	assert.Equal(t, "2g", cfg.Sandbox.MemoryLimit)
	assert.Equal(t, 1.0, cfg.Sandbox.CPULimit)
	assert.Equal(t, 30*time.Minute, cfg.Sandbox.Sessions.TTL)
	assert.Equal(t, 4*time.Hour, cfg.Sandbox.Sessions.MaxDuration)
	assert.Equal(t, 10, cfg.Sandbox.Sessions.MaxSessions)
	assert.Equal(t, 2490, cfg.Observability.MetricsPort)
	assert.Equal(t, "http://localhost:18081", cfg.Proxy.URL)
}

func TestValidate_ProxyURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{
			name:    "valid HTTP URL",
			url:     "http://localhost:18081",
			wantErr: false,
		},
		{
			name:    "valid HTTPS URL",
			url:     "https://proxy.example.com",
			wantErr: false,
		},
		{
			name:    "missing scheme",
			url:     "localhost:18081",
			wantErr: true,
		},
		{
			name:    "empty URL",
			url:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Server: ServerConfig{Port: 2480},
				Sandbox: SandboxConfig{
					Image: "test:latest",
				},
				Proxy: ProxyConfig{
					URL: tt.url,
				},
				Auth: AuthConfig{
					Tokens: TokensConfig{SecretKey: "test-secret"},
				},
			}
			applyDefaults(cfg)
			
			err := cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestCheckCommonMisconfigurations(t *testing.T) {
	tests := []struct {
		name             string
		config           *Config
		expectedWarnings int
	}{
		{
			name: "localhost proxy URL",
			config: &Config{
				Proxy: ProxyConfig{
					URL: "http://localhost:18081",
				},
				Auth: AuthConfig{
					Enabled: false,
				},
				Sandbox: SandboxConfig{
					Timeout: 60,
				},
			},
			expectedWarnings: 2, // localhost + auth disabled
		},
		{
			name: "http without localhost",
			config: &Config{
				Proxy: ProxyConfig{
					URL: "http://proxy.example.com",
				},
				Auth: AuthConfig{
					Enabled: true,
				},
				Sandbox: SandboxConfig{
					Timeout: 60,
				},
			},
			expectedWarnings: 1, // http without TLS
		},
		{
			name: "weak JWT secret",
			config: &Config{
				Proxy: ProxyConfig{
					URL: "https://proxy.example.com",
				},
				Auth: AuthConfig{
					Enabled: true,
					Tokens: TokensConfig{
						SecretKey: "short",
					},
				},
				Sandbox: SandboxConfig{
					Timeout: 60,
				},
			},
			expectedWarnings: 1, // weak secret
		},
		{
			name: "long timeout",
			config: &Config{
				Proxy: ProxyConfig{
					URL: "https://proxy.example.com",
				},
				Auth: AuthConfig{
					Enabled: true,
				},
				Sandbox: SandboxConfig{
					Timeout: 400,
				},
			},
			expectedWarnings: 1, // long timeout
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			warnings := checkCommonMisconfigurations(tt.config)
			assert.GreaterOrEqual(t, len(warnings), tt.expectedWarnings, 
				"Expected at least %d warnings, got %d: %v", tt.expectedWarnings, len(warnings), warnings)
		})
	}
}

func TestConfig_Validate_Storage(t *testing.T) {
	tests := []struct {
		name    string
		storage *StorageConfig
		wantErr bool
	}{
		{
			name: "valid storage config",
			storage: &StorageConfig{
				Endpoint:  "http://minio:9000",
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				Bucket:    "mcp",
				Region:    "us-east-1",
			},
			wantErr: false,
		},
		{
			name: "missing endpoint",
			storage: &StorageConfig{
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				Bucket:    "mcp",
				Region:    "us-east-1",
			},
			wantErr: true,
		},
		{
			name: "missing bucket",
			storage: &StorageConfig{
				Endpoint:  "http://minio:9000",
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				Region:    "us-east-1",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &Config{
				Server: ServerConfig{Port: 2480},
				Sandbox: SandboxConfig{
					Image: "test:latest",
				},
				Proxy: ProxyConfig{
					URL: "http://localhost:18081",
				},
				Auth: AuthConfig{
					Tokens: TokensConfig{SecretKey: "test-secret"},
				},
				Storage: tt.storage,
			}
			applyDefaults(cfg)
			
			err := cfg.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestGetValidationErrors(t *testing.T) {
	// Test with validation errors
	verrs := validation.ValidationErrors{
		{Field: "test", Message: "error"},
	}
	
	result, ok := GetValidationErrors(verrs)
	assert.True(t, ok)
	assert.Len(t, result, 1)
	
	// Test with regular error
	regularErr := assert.AnError
	result, ok = GetValidationErrors(regularErr)
	assert.False(t, ok)
	assert.Nil(t, result)
}
