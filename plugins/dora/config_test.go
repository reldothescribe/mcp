package dora

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfig_Validate(t *testing.T) {
	// Dora config always validates successfully since it has no required fields
	tests := []struct {
		name   string
		config Config
	}{
		{
			name:   "empty config",
			config: Config{},
		},
		{
			name: "enabled explicitly true",
			config: Config{
				Enabled: boolPtr(true),
			},
		},
		{
			name: "disabled explicitly",
			config: Config{
				Enabled: boolPtr(false),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			assert.NoError(t, err, "Dora config should always validate")
		})
	}
}

func TestConfig_ApplyDefaults(t *testing.T) {
	cfg := Config{}
	cfg.ApplyDefaults()
	// ApplyDefaults is a no-op for Dora
	assert.Nil(t, cfg.Enabled)
}

func TestConfig_IsEnabled(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		expected bool
	}{
		{
			name:     "nil defaults to true",
			config:   Config{Enabled: nil},
			expected: true,
		},
		{
			name:     "explicitly true",
			config:   Config{Enabled: boolPtr(true)},
			expected: true,
		},
		{
			name:     "explicitly false",
			config:   Config{Enabled: boolPtr(false)},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.config.IsEnabled())
		})
	}
}

func boolPtr(b bool) *bool {
	return &b
}
