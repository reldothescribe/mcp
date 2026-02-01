package validation

import (
	"testing"
)

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name     string
		verr     ValidationError
		expected string
	}{
		{
			name: "simple error",
			verr: ValidationError{
				Field:   "server.port",
				Message: "port must be between 1 and 65535",
				Code:    "range",
			},
			expected: "validation error at 'server.port': port must be between 1 and 65535",
		},
		{
			name: "error with suggestions",
			verr: ValidationError{
				Field:   "proxy.url",
				Message: "invalid URL format",
				Code:    "invalid_url",
				Suggestions: []string{
					"Try 'http://localhost:18081'",
					"Ensure URL includes scheme",
				},
			},
			expected: "validation error at 'proxy.url': invalid URL format\n  Did you mean:\n    - Try 'http://localhost:18081'\n    - Ensure URL includes scheme",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.verr.Error()
			if got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestValidationErrors_Error(t *testing.T) {
	tests := []struct {
		name     string
		verrs    ValidationErrors
		expected string
	}{
		{
			name:     "no errors",
			verrs:    ValidationErrors{},
			expected: "no validation errors",
		},
		{
			name: "single error",
			verrs: ValidationErrors{
				{Field: "server.port", Message: "port is required"},
			},
			expected: "validation error at 'server.port': port is required",
		},
		{
			name: "multiple errors",
			verrs: ValidationErrors{
				{Field: "server.port", Message: "port is required"},
				{Field: "proxy.url", Message: "url is invalid"},
			},
			expected: "2 validation errors found:\n1. validation error at 'server.port': port is required\n2. validation error at 'proxy.url': url is invalid\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.verrs.Error()
			if got != tt.expected {
				t.Errorf("Error() = %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestValidationErrors_HasErrors(t *testing.T) {
	tests := []struct {
		name     string
		verrs    ValidationErrors
		expected bool
	}{
		{
			name:     "no errors",
			verrs:    ValidationErrors{},
			expected: false,
		},
		{
			name:     "has errors",
			verrs:    ValidationErrors{{Field: "test", Message: "error"}},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.verrs.HasErrors()
			if got != tt.expected {
				t.Errorf("HasErrors() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name     string
		url      string
		expected bool
	}{
		{
			name:     "valid HTTP URL",
			url:      "http://localhost:8080",
			expected: true,
		},
		{
			name:     "valid HTTPS URL",
			url:      "https://example.com/path",
			expected: true,
		},
		{
			name:     "empty URL",
			url:      "",
			expected: false,
		},
		{
			name:     "missing scheme",
			url:      "localhost:8080",
			expected: false,
		},
		{
			name:     "missing host",
			url:      "http://",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidURL(tt.url)
			if got != tt.expected {
				t.Errorf("IsValidURL(%q) = %v, want %v", tt.url, got, tt.expected)
			}
		})
	}
}

func TestIsValidHostPort(t *testing.T) {
	tests := []struct {
		name     string
		hostport string
		expected bool
	}{
		{
			name:     "valid localhost",
			hostport: "localhost:8080",
			expected: true,
		},
		{
			name:     "valid hostname",
			hostport: "clickhouse.example.com:8123",
			expected: true,
		},
		{
			name:     "valid IP",
			hostport: "127.0.0.1:9000",
			expected: true,
		},
		{
			name:     "missing port",
			hostport: "localhost",
			expected: false,
		},
		{
			name:     "empty",
			hostport: "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsValidHostPort(tt.hostport)
			if got != tt.expected {
				t.Errorf("IsValidHostPort(%q) = %v, want %v", tt.hostport, got, tt.expected)
			}
		})
	}
}

func TestSuggestSimilarFields(t *testing.T) {
	validFields := []string{"host", "port", "username", "password", "database", "timeout"}

	tests := []struct {
		name         string
		provided     string
		validFields  []string
		expectedLen  int
		shouldContain string
	}{
		{
			name:         "typo in host",
			provided:     "hst",
			validFields:  validFields,
			expectedLen:  1,
			shouldContain: "host",
		},
		{
			name:         "case insensitive match",
			provided:     "HOST",
			validFields:  validFields,
			expectedLen:  1,
			shouldContain: "host",
		},
		{
			name:         "no matches",
			provided:     "xyz",
			validFields:  validFields,
			expectedLen:  0,
			shouldContain: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SuggestSimilarFields(tt.provided, tt.validFields)
			if len(got) != tt.expectedLen {
				t.Errorf("SuggestSimilarFields() returned %d suggestions, want %d", len(got), tt.expectedLen)
			}
			if tt.shouldContain != "" {
				found := false
				for _, s := range got {
					if s == tt.shouldContain {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("SuggestSimilarFields() should contain %q, got %v", tt.shouldContain, got)
				}
			}
		})
	}
}
