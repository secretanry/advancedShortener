package test_types

import (
	"time"

	"base/services/url_shortener"
	"base/structs"
)

// CreateTestShortURL creates a test ShortURL
func CreateTestShortURL() *url_shortener.ShortURL {
	now := time.Now()
	return &url_shortener.ShortURL{
		ID:          1,
		ShortCode:   "test123",
		OriginalURL: "https://www.example.com",
		CustomCode:  stringPtr("test-code"),
		ClickCount:  0,
		IsActive:    true,
		ExpiresAt:   &now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// CreateTestClickAnalytics creates test click analytics
func CreateTestClickAnalytics() []url_shortener.ClickAnalytics {
	now := time.Now()
	return []url_shortener.ClickAnalytics{
		{
			ID:         1,
			ShortURLID: 1,
			IPAddress:  "192.168.1.1",
			UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			Referer:    "https://www.google.com",
			ClickedAt:  now,
		},
		{
			ID:         2,
			ShortURLID: 1,
			IPAddress:  "192.168.1.2",
			UserAgent:  "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
			Referer:    "https://www.bing.com",
			ClickedAt:  now.Add(-time.Hour),
		},
	}
}

// CreateTestCreateRequest creates a test ShortenRequest
func CreateTestCreateRequest() *structs.ShortenRequest {
	expiresAt := time.Now().Add(24 * time.Hour).Format(time.RFC3339)
	return &structs.ShortenRequest{
		URL:        "https://www.example.com",
		CustomCode: stringPtr("test-code"),
		ExpiresAt:  &expiresAt,
	}
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
