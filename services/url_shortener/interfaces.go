package url_shortener

import (
	"context"
	"time"

	"base/structs"
)

// URLShortenerService defines the interface for URL shortening operations
type URLShortenerService interface {
	CreateShortURL(ctx context.Context, req *structs.ShortenRequest) (*structs.ShortenResponse, error)
	GetOriginalURL(ctx context.Context, shortCode string) (string, error)
	RecordClick(ctx context.Context, shortCode string, req *structs.RedirectRequest) error
	GetAnalytics(ctx context.Context, shortCode string, limit int) (*structs.AnalyticsResponse, error)
}

// URLShortenerRepository defines the interface for URL shortening data operations
type URLShortenerRepository interface {
	CreateShortURL(ctx context.Context, shortURL *ShortURL) error
	GetShortURLByCode(ctx context.Context, code string) (*ShortURL, error)
	GetShortURLByCustomCode(ctx context.Context, customCode string) (*ShortURL, error)
	IncrementClickCount(ctx context.Context, shortURLID uint) error
	CreateClickAnalytics(ctx context.Context, analytics *ClickAnalytics) error
	GetClickAnalyticsByShortURLID(ctx context.Context, shortURLID uint, limit int) ([]ClickAnalytics, error)
}

// URLShortenerCache defines the interface for URL shortening cache operations
type URLShortenerCache interface {
	Set(ctx context.Context, key string, value string, expiration time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error
}

// ShortURL represents a short URL in the database
type ShortURL struct {
	ID          uint       `json:"id"`
	ShortCode   string     `json:"short_code"`
	OriginalURL string     `json:"original_url"`
	CustomCode  *string    `json:"custom_code,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	IsActive    bool       `json:"is_active"`
	ClickCount  int64      `json:"click_count"`
}

// ClickAnalytics represents click analytics data
type ClickAnalytics struct {
	ID         uint      `json:"id"`
	ShortURLID uint      `json:"short_url_id"`
	UserAgent  string    `json:"user_agent"`
	IPAddress  string    `json:"ip_address"`
	Referer    string    `json:"referer"`
	Country    string    `json:"country"`
	City       string    `json:"city"`
	ClickedAt  time.Time `json:"clicked_at"`
	DeviceType string    `json:"device_type"`
	Browser    string    `json:"browser"`
	OS         string    `json:"os"`
}

// ToResponse converts ShortURL to API response
func (s *ShortURL) ToResponse() *structs.ShortenResponse {
	return &structs.ShortenResponse{
		ShortURL:    "/s/" + s.ShortCode,
		OriginalURL: s.OriginalURL,
		ShortCode:   s.ShortCode,
		CreatedAt:   s.CreatedAt,
		ExpiresAt:   s.ExpiresAt,
	}
}

// ToAnalyticsResponse converts ShortURL to analytics response
func (s *ShortURL) ToAnalyticsResponse(clicks []ClickAnalytics) *structs.AnalyticsResponse {
	clickData := make([]structs.ClickAnalyticsData, len(clicks))
	for i, click := range clicks {
		clickData[i] = structs.ClickAnalyticsData{
			ID:         click.ID,
			UserAgent:  click.UserAgent,
			IPAddress:  click.IPAddress,
			Referer:    click.Referer,
			Country:    click.Country,
			City:       click.City,
			ClickedAt:  click.ClickedAt,
			DeviceType: click.DeviceType,
			Browser:    click.Browser,
			OS:         click.OS,
		}
	}

	return &structs.AnalyticsResponse{
		ShortCode:   s.ShortCode,
		OriginalURL: s.OriginalURL,
		TotalClicks: s.ClickCount,
		CreatedAt:   s.CreatedAt,
		ExpiresAt:   s.ExpiresAt,
		IsActive:    s.IsActive,
		Clicks:      clickData,
	}
}
