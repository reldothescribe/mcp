package loki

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
				Instances: []InstanceConfig{
					{
						Name: "mainnet-logs",
						URL:  "http://localhost:3100",
					},
				},
			},
			wantErr: false,
		},
		{
			name:    "empty instances",
			config:  Config{Instances: []InstanceConfig{}},
			wantErr: true,
			errMsg:  "instances",
		},
		{
			name: "missing name",
			config: Config{
				Instances: []InstanceConfig{
					{
						URL: "http://localhost:3100",
					},
				},
			},
			wantErr: true,
			errMsg:  "name",
		},
		{
			name: "missing URL",
			config: Config{
				Instances: []InstanceConfig{
					{
						Name: "mainnet-logs",
					},
				},
			},
			wantErr: true,
			errMsg:  "url",
		},
		{
			name: "invalid URL",
			config: Config{
				Instances: []InstanceConfig{
					{
						Name: "mainnet-logs",
						URL:  "not-a-url",
					},
				},
			},
			wantErr: true,
			errMsg:  "url",
		},
		{
			name: "duplicate names",
			config: Config{
				Instances: []InstanceConfig{
					{
						Name: "logs",
						URL:  "http://localhost:3100",
					},
					{
						Name: "logs",
						URL:  "http://other:3100",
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
		Instances: []InstanceConfig{
			{
				Name: "mainnet-logs",
				URL:  "http://localhost:3100",
			},
			{
				Name:    "testnet-logs",
				URL:     "http://localhost:3101",
				Timeout: 45,
			},
		},
	}

	cfg.ApplyDefaults()

	assert.Equal(t, 60, cfg.Instances[0].Timeout)
	assert.Equal(t, 45, cfg.Instances[1].Timeout)
}
