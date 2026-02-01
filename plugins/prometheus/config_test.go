package prometheus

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
						Name: "mainnet",
						URL:  "http://localhost:9090",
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
						URL: "http://localhost:9090",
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
						Name: "mainnet",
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
						Name: "mainnet",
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
						Name: "mainnet",
						URL:  "http://localhost:9090",
					},
					{
						Name: "mainnet",
						URL:  "http://other:9090",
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
				Name: "mainnet",
				URL:  "http://localhost:9090",
			},
			{
				Name:    "testnet",
				URL:     "http://localhost:9091",
				Timeout: 30,
			},
		},
	}

	cfg.ApplyDefaults()

	assert.Equal(t, 60, cfg.Instances[0].Timeout)
	assert.Equal(t, 30, cfg.Instances[1].Timeout)
}
