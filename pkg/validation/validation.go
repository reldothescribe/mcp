// Package validation provides enhanced configuration validation with detailed error messages.
package validation

import (
	"fmt"
	"net/url"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
)

// ValidationError represents a single validation error with context and suggestions.
type ValidationError struct {
	Field       string   `json:"field"`
	Value       any      `json:"value,omitempty"`
	Message     string   `json:"message"`
	Code        string   `json:"code"`
	Suggestions []string `json:"suggestions,omitempty"`
}

// Error implements the error interface.
func (v ValidationError) Error() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("validation error at '%s': %s", v.Field, v.Message))
	if len(v.Suggestions) > 0 {
		sb.WriteString("\n  Did you mean:")
		for _, s := range v.Suggestions {
			sb.WriteString(fmt.Sprintf("\n    - %s", s))
		}
	}
	return sb.String()
}

// ValidationErrors is a collection of validation errors.
type ValidationErrors []ValidationError

// Error implements the error interface.
func (v ValidationErrors) Error() string {
	if len(v) == 0 {
		return "no validation errors"
	}
	if len(v) == 1 {
		return v[0].Error()
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%d validation errors found:\n", len(v)))
	for i, err := range v {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, err.Error()))
	}
	return sb.String()
}

// HasErrors returns true if there are validation errors.
func (v ValidationErrors) HasErrors() bool {
	return len(v) > 0
}

// Validator is the enhanced configuration validator.
type Validator struct {
	validate *validator.Validate
}

// New creates a new enhanced validator.
func New() *Validator {
	v := validator.New()
	
	// Register custom validators
	v.RegisterValidation("url", validateURL)
	v.RegisterValidation("hostport", validateHostPort)
	v.RegisterValidation("duration", validateDuration)
	v.RegisterValidation("memory", validateMemoryLimit)
	
	// Register custom error messages
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := fld.Tag.Get("yaml")
		if name == "" {
			return fld.Name
		}
		// Remove omitempty from yaml tag
		if idx := strings.Index(name, ","); idx != -1 {
			name = name[:idx]
		}
		return name
	})
	
	return &Validator{validate: v}
}

// Struct validates a struct using struct tags.
func (v *Validator) Struct(obj any) error {
	if err := v.validate.Struct(obj); err != nil {
		return v.translateValidationErrors(err)
	}
	return nil
}

// ValidateWithContext validates with custom context path.
func (v *Validator) ValidateWithContext(obj any, context string) error {
	if err := v.Struct(obj); err != nil {
		if verrs, ok := err.(ValidationErrors); ok {
			for i := range verrs {
				if context != "" {
					verrs[i].Field = context + "." + verrs[i].Field
				}
			}
			return verrs
		}
		return fmt.Errorf("%s: %w", context, err)
	}
	return nil
}

// translateValidationErrors converts validator errors to our enhanced format.
func (v *Validator) translateValidationErrors(err error) error {
	if err == nil {
		return nil
	}
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		errs := make(ValidationErrors, 0, len(validationErrors))
		for _, e := range validationErrors {
			verr := ValidationError{
				Field:   e.Field(),
				Value:   e.Value(),
				Code:    e.Tag(),
				Message: getErrorMessage(e),
			}
			verr.Suggestions = generateSuggestions(e)
			errs = append(errs, verr)
		}
		return errs
	}
	return err
}

// getErrorMessage returns a human-readable error message for a validation error.
func getErrorMessage(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", e.Field())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", e.Field())
	case "hostport":
		return fmt.Sprintf("%s must be a valid host:port combination", e.Field())
	case "duration":
		return fmt.Sprintf("%s must be a valid duration (e.g., '30m', '1h', '24h')", e.Field())
	case "memory":
		return fmt.Sprintf("%s must be a valid memory limit (e.g., '512m', '2g', '1gb')", e.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s", e.Field(), e.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", e.Field(), e.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", e.Field(), e.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", e.Field(), e.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", e.Field(), e.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", e.Field(), e.Param())
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", e.Field(), e.Param())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", e.Field())
	default:
		return fmt.Sprintf("%s failed validation for '%s'", e.Field(), e.Tag())
	}
}

// generateSuggestions provides helpful suggestions for fixing common errors.
func generateSuggestions(e validator.FieldError) []string {
	suggestions := []string{}
	
	switch e.Tag() {
	case "required":
		field := e.Field()
		suggestions = append(suggestions, 
			fmt.Sprintf("Add %s to your configuration file", field),
			fmt.Sprintf("Set the %s environment variable", field),
		)
		if strings.Contains(strings.ToLower(field), "url") {
			suggestions = append(suggestions, "Ensure the URL includes the scheme (http:// or https://)")
		}
	case "url":
		val := fmt.Sprintf("%v", e.Value())
		if !strings.HasPrefix(val, "http://") && !strings.HasPrefix(val, "https://") {
			suggestions = append(suggestions, 
				fmt.Sprintf("Try 'http://%s' or 'https://%s'", val, val),
			)
		}
		if strings.HasSuffix(val, "/") {
			suggestions = append(suggestions, "Remove the trailing slash from the URL")
		}
	case "hostport":
		val := fmt.Sprintf("%v", e.Value())
		if !strings.Contains(val, ":") {
			suggestions = append(suggestions, 
				fmt.Sprintf("Try '%s:8080' or '%s:9000'", val, val),
			)
		}
	case "oneof":
		validOptions := strings.Split(e.Param(), " ")
		if len(validOptions) > 0 {
			suggestions = append(suggestions, fmt.Sprintf("Valid options are: %s", strings.Join(validOptions, ", ")))
		}
	}
	
	return suggestions
}

// Custom validators

var (
	// hostPortRegex matches host:port format
	hostPortRegex = regexp.MustCompile(`^[a-zA-Z0-9.-]+:\d+$`)
	// durationRegex matches duration strings like 30m, 1h, 24h
	durationRegex = regexp.MustCompile(`^(\d+(\.\d+)?)(ns|us|µs|ms|s|m|h)$`)
	// memoryRegex matches memory limits like 512m, 2g, 1gb
	memoryRegex = regexp.MustCompile(`^\d+(\.\d+)?\s*[kmgtp]?b?$`)
)

func validateURL(fl validator.FieldLevel) bool {
	urlStr := fl.Field().String()
	if urlStr == "" {
		return true // Allow empty (use 'required' tag to enforce non-empty)
	}
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	return u.Scheme != "" && u.Host != ""
}

func validateHostPort(fl validator.FieldLevel) bool {
	hp := fl.Field().String()
	if hp == "" {
		return true
	}
	return hostPortRegex.MatchString(hp)
}

func validateDuration(fl validator.FieldLevel) bool {
	d := fl.Field().String()
	if d == "" {
		return true
	}
	return durationRegex.MatchString(d)
}

func validateMemoryLimit(fl validator.FieldLevel) bool {
	m := fl.Field().String()
	if m == "" {
		return true
	}
	return memoryRegex.MatchString(strings.ToLower(m))
}

// Common validation helpers

// IsValidURL checks if a string is a valid URL.
func IsValidURL(s string) bool {
	if s == "" {
		return false
	}
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return u.Scheme != "" && u.Host != ""
}

// IsValidHostPort checks if a string is in host:port format.
func IsValidHostPort(s string) bool {
	return hostPortRegex.MatchString(s)
}

// SuggestSimilarFields provides suggestions when a field name might be misspelled.
func SuggestSimilarFields(provided string, validFields []string) []string {
	var suggestions []string
	providedLower := strings.ToLower(provided)
	
	for _, field := range validFields {
		fieldLower := strings.ToLower(field)
		// Exact match (case insensitive)
		if fieldLower == providedLower {
			suggestions = append(suggestions, field)
			continue
		}
		// Starts with
		if strings.HasPrefix(fieldLower, providedLower) || strings.HasPrefix(providedLower, fieldLower) {
			suggestions = append(suggestions, field)
			continue
		}
		// Contains
		if strings.Contains(fieldLower, providedLower) || strings.Contains(providedLower, fieldLower) {
			suggestions = append(suggestions, field)
		}
	}
	
	return suggestions
}
