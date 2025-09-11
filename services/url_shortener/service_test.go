package url_shortener

import (
	"context"
	"testing"
	"time"

	"base/structs"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURLShortenerServiceImpl_CreateShortURL(t *testing.T) {
	tests := []struct {
		name           string
		request        *structs.ShortenRequest
		expectedError  string
		validateResult func(*testing.T, *structs.ShortenResponse)
	}{
		{
			name: "successful creation with custom code",
			request: &structs.ShortenRequest{
				URL:        "https://www.example.com",
				CustomCode: stringPtr("test-code"),
			},
			expectedError: "",
			validateResult: func(t *testing.T, result *structs.ShortenResponse) {
				require.NotNil(t, result)
				assert.Equal(t, "test-code", result.ShortCode)
				assert.Equal(t, "https://www.example.com", result.OriginalURL)
				assert.NotEmpty(t, result.ShortURL)
			},
		},
		{
			name: "successful creation without custom code",
			request: &structs.ShortenRequest{
				URL: "https://www.google.com",
			},
			expectedError: "",
			validateResult: func(t *testing.T, result *structs.ShortenResponse) {
				require.NotNil(t, result)
				assert.NotEmpty(t, result.ShortCode)
				assert.Equal(t, "https://www.google.com", result.OriginalURL)
				assert.NotEmpty(t, result.ShortURL)
			},
		},
		{
			name: "invalid URL",
			request: &structs.ShortenRequest{
				URL: "not-a-url",
			},
			expectedError: "",
		},
		{
			name: "empty URL",
			request: &structs.ShortenRequest{
				URL: "",
			},
			expectedError: "URL cannot be empty",
		},
		{
			name: "URL with expiration",
			request: &structs.ShortenRequest{
				URL:       "https://www.example.com",
				ExpiresAt: stringPtr(time.Now().Add(24 * time.Hour).Format(time.RFC3339)),
			},
			expectedError: "",
			validateResult: func(t *testing.T, result *structs.ShortenResponse) {
				require.NotNil(t, result)
				assert.NotEmpty(t, result.ShortCode)
				assert.Equal(t, "https://www.example.com", result.OriginalURL)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &URLShortenerServiceImpl{
				repo:  &mockRepository{},
				cache: &mockCache{},
			}

			result, err := service.CreateShortURL(context.Background(), tt.request)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
				if tt.validateResult != nil {
					tt.validateResult(t, result)
				}
			}
		})
	}
}

func TestURLShortenerServiceImpl_GetOriginalURL(t *testing.T) {
	tests := []struct {
		name           string
		shortCode      string
		expectedError  string
		expectedURL    string
		validateResult func(*testing.T, string)
	}{
		{
			name:          "successful retrieval",
			shortCode:     "test123",
			expectedError: "",
			expectedURL:   "https://www.example.com",
			validateResult: func(t *testing.T, url string) {
				assert.Equal(t, "https://www.example.com", url)
			},
		},
		{
			name:          "short code not found",
			shortCode:     "nonexistent",
			expectedError: "short URL not found",
		},
		{
			name:          "empty short code",
			shortCode:     "",
			expectedError: "short URL not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &URLShortenerServiceImpl{
				repo:  &mockRepository{},
				cache: &mockCache{},
			}

			result, err := service.GetOriginalURL(context.Background(), tt.shortCode)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
				if tt.validateResult != nil {
					tt.validateResult(t, result)
				}
			}
		})
	}
}

func TestURLShortenerServiceImpl_RecordClick(t *testing.T) {
	tests := []struct {
		name          string
		shortCode     string
		ipAddress     string
		userAgent     string
		expectedError string
	}{
		{
			name:          "successful click recording",
			shortCode:     "test123",
			ipAddress:     "192.168.1.1",
			userAgent:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			expectedError: "",
		},
		{
			name:          "short code not found",
			shortCode:     "nonexistent",
			ipAddress:     "192.168.1.1",
			userAgent:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			expectedError: "short URL not found",
		},
		{
			name:          "empty short code",
			shortCode:     "",
			ipAddress:     "192.168.1.1",
			userAgent:     "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			expectedError: "short URL not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &URLShortenerServiceImpl{
				repo:  &mockRepository{},
				cache: &mockCache{},
			}

			req := &structs.RedirectRequest{
				IPAddress: tt.ipAddress,
				UserAgent: tt.userAgent,
			}
			err := service.RecordClick(context.Background(), tt.shortCode, req)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestURLShortenerServiceImpl_GetAnalytics(t *testing.T) {
	tests := []struct {
		name           string
		shortCode      string
		expectedError  string
		validateResult func(*testing.T, *structs.AnalyticsResponse)
	}{
		{
			name:          "successful analytics retrieval",
			shortCode:     "test123",
			expectedError: "",
			validateResult: func(t *testing.T, result *structs.AnalyticsResponse) {
				require.NotNil(t, result)
				assert.Equal(t, "test123", result.ShortCode)
				assert.GreaterOrEqual(t, result.TotalClicks, int64(0))
				assert.NotNil(t, result.Clicks)
			},
		},
		{
			name:          "short code not found",
			shortCode:     "nonexistent",
			expectedError: "short URL not found",
		},
		{
			name:          "empty short code",
			shortCode:     "",
			expectedError: "short URL not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &URLShortenerServiceImpl{
				repo:  &mockRepository{},
				cache: &mockCache{},
			}

			result, err := service.GetAnalytics(context.Background(), tt.shortCode, 100)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
				if tt.validateResult != nil {
					tt.validateResult(t, result)
				}
			}
		})
	}
}

type mockRepository struct{}

func (m *mockRepository) CreateShortURL(ctx context.Context, shortURL *ShortURL) error {
	return nil
}

func (m *mockRepository) GetShortURLByCode(ctx context.Context, code string) (*ShortURL, error) {
	if code == "test123" {
		return &ShortURL{
			ID:          1,
			ShortCode:   "test123",
			OriginalURL: "https://www.example.com",
			CustomCode:  stringPtr("test-code"),
			ClickCount:  0,
			IsActive:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}, nil
	}
	return nil, assert.AnError
}

func (m *mockRepository) GetShortURLByCustomCode(ctx context.Context, customCode string) (*ShortURL, error) {
	return nil, assert.AnError
}

func (m *mockRepository) IncrementClickCount(ctx context.Context, shortURLID uint) error {
	return nil
}

func (m *mockRepository) CreateClickAnalytics(ctx context.Context, analytics *ClickAnalytics) error {
	return nil
}

func (m *mockRepository) GetClickAnalyticsByShortURLID(ctx context.Context, shortURLID uint, limit int) ([]ClickAnalytics, error) {
	return []ClickAnalytics{
		{
			ID:         1,
			ShortURLID: shortURLID,
			IPAddress:  "192.168.1.1",
			UserAgent:  "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
			Referer:    "https://www.google.com",
			ClickedAt:  time.Now(),
		},
	}, nil
}

type mockCache struct{}

func (m *mockCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	return nil
}

func (m *mockCache) Get(ctx context.Context, key string) (string, error) {
	if key == "short_url:test123" {
		return "https://www.example.com", nil
	}
	return "", assert.AnError
}

func (m *mockCache) Delete(ctx context.Context, key string) error {
	return nil
}

func stringPtr(s string) *string {
	return &s
}
