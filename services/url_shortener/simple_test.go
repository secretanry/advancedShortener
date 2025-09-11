package url_shortener

import (
	"testing"
)

func TestParseExpirationTime(t *testing.T) {
	service := &URLShortenerServiceImpl{}

	tests := []struct {
		name        string
		timeStr     string
		expectError bool
	}{
		{
			name:        "RFC3339 format",
			timeStr:     "2025-12-31T23:59:59Z",
			expectError: false,
		},
		{
			name:        "ISO 8601 without timezone",
			timeStr:     "2025-12-31T23:59:59",
			expectError: false,
		},
		{
			name:        "Date only",
			timeStr:     "2025-12-31",
			expectError: false,
		},
		{
			name:        "Date and time without seconds",
			timeStr:     "2025-12-31T23:59",
			expectError: false,
		},
		{
			name:        "Invalid format",
			timeStr:     "invalid-date",
			expectError: true,
		},
		{
			name:        "Empty string",
			timeStr:     "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.parseExpirationTime(tt.timeStr)

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				if !result.IsZero() {
					t.Errorf("Expected zero time but got %v", result)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result.IsZero() {
					t.Errorf("Expected non-zero time but got zero time")
				}
			}
		})
	}
}

func TestGenerateShortCode(t *testing.T) {
	service := &URLShortenerServiceImpl{}

	// Test that generated codes are unique
	codes := make(map[string]bool)
	for i := 0; i < 100; i++ {
		code, err := service.GenerateShortCode(6)
		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if len(code) != 6 {
			t.Errorf("Expected code length 6, got %d", len(code))
		}
		if codes[code] {
			t.Errorf("Duplicate code generated: %s", code)
		}
		codes[code] = true
	}
}

func TestValidateURL(t *testing.T) {
	service := &URLShortenerServiceImpl{}

	tests := []struct {
		name        string
		url         string
		expectError bool
	}{
		{
			name:        "Valid HTTP URL",
			url:         "http://example.com",
			expectError: false,
		},
		{
			name:        "Valid HTTPS URL",
			url:         "https://example.com",
			expectError: false,
		},
		{
			name:        "Valid URL with path",
			url:         "https://example.com/path/to/resource",
			expectError: false,
		},
		{
			name:        "Invalid URL (becomes https://not-a-url)",
			url:         "not-a-url",
			expectError: false,
		},
		{
			name:        "Empty URL",
			url:         "",
			expectError: true,
		},
		{
			name:        "URL without protocol (auto-adds https)",
			url:         "example.com",
			expectError: false,
		},
		{
			name:        "Invalid URL with invalid characters",
			url:         "https://[invalid-url",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateURL(tt.url)
			if tt.expectError && err == nil {
				t.Errorf("Expected error but got none for URL: %s", tt.url)
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v for URL: %s", err, tt.url)
			}
		})
	}
}
