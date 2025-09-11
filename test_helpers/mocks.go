package test_helpers

import (
	"context"
	"time"

	"base/structs"

	"github.com/stretchr/testify/mock"
)

// MockURLShortenerRepository is a mock implementation of URLShortenerRepository
type MockURLShortenerRepository struct {
	mock.Mock
}

func (m *MockURLShortenerRepository) CreateShortURL(ctx context.Context, shortURL interface{}) error {
	args := m.Called(ctx, shortURL)
	return args.Error(0)
}

func (m *MockURLShortenerRepository) GetShortURLByCode(ctx context.Context, code string) (interface{}, error) {
	args := m.Called(ctx, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockURLShortenerRepository) GetShortURLByCustomCode(ctx context.Context, customCode string) (interface{}, error) {
	args := m.Called(ctx, customCode)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

func (m *MockURLShortenerRepository) IncrementClickCount(ctx context.Context, shortURLID uint) error {
	args := m.Called(ctx, shortURLID)
	return args.Error(0)
}

func (m *MockURLShortenerRepository) CreateClickAnalytics(ctx context.Context, analytics interface{}) error {
	args := m.Called(ctx, analytics)
	return args.Error(0)
}

func (m *MockURLShortenerRepository) GetClickAnalyticsByShortURLID(ctx context.Context, shortURLID uint, limit int) (interface{}, error) {
	args := m.Called(ctx, shortURLID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0), args.Error(1)
}

// MockURLShortenerCache is a mock implementation of URLShortenerCache
type MockURLShortenerCache struct {
	mock.Mock
}

func (m *MockURLShortenerCache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	args := m.Called(ctx, key, value, expiration)
	return args.Error(0)
}

func (m *MockURLShortenerCache) Get(ctx context.Context, key string) (string, error) {
	args := m.Called(ctx, key)
	return args.String(0), args.Error(1)
}

func (m *MockURLShortenerCache) Delete(ctx context.Context, key string) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

// MockURLShortenerService is a mock implementation of URLShortenerService
type MockURLShortenerService struct {
	mock.Mock
}

func (m *MockURLShortenerService) CreateShortURL(ctx context.Context, req *structs.ShortenRequest) (*structs.ShortenResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.ShortenResponse), args.Error(1)
}

func (m *MockURLShortenerService) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	args := m.Called(ctx, shortCode)
	return args.String(0), args.Error(1)
}

func (m *MockURLShortenerService) RecordClick(ctx context.Context, shortCode string, req *structs.RedirectRequest) error {
	args := m.Called(ctx, shortCode, req)
	return args.Error(0)
}

func (m *MockURLShortenerService) GetAnalytics(ctx context.Context, shortCode string, limit int) (*structs.AnalyticsResponse, error) {
	args := m.Called(ctx, shortCode, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*structs.AnalyticsResponse), args.Error(1)
}

// TestData contains common test data
type TestData struct {
	ValidURL        string
	ValidCustomCode string
	InvalidURL      string
	ExpiredTime     time.Time
	ValidTime       time.Time
	SampleUserAgent string
	SampleIPAddress string
	SampleReferer   string
}

// GetTestData returns common test data
func GetTestData() *TestData {
	now := time.Now()
	return &TestData{
		ValidURL:        "https://www.example.com",
		ValidCustomCode: "test-code",
		InvalidURL:      "not-a-url",
		ExpiredTime:     now.Add(-24 * time.Hour),
		ValidTime:       now.Add(24 * time.Hour),
		SampleUserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		SampleIPAddress: "192.168.1.1",
		SampleReferer:   "https://www.google.com",
	}
}
