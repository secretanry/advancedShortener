package structs

import "time"

// ShortenRequest represents the request to create a short URL
type ShortenRequest struct {
	URL        string  `json:"url" binding:"required"`
	CustomCode *string `json:"custom_code,omitempty"`
	ExpiresAt  *string `json:"expires_at,omitempty"` // ISO 8601 format
}

// ShortenResponse represents the response after creating a short URL
type ShortenResponse struct {
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	ShortCode   string     `json:"short_code"`
	CreatedAt   time.Time  `json:"created_at"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// AnalyticsResponse represents the analytics data for a short URL
type AnalyticsResponse struct {
	ShortCode   string               `json:"short_code"`
	OriginalURL string               `json:"original_url"`
	TotalClicks int64                `json:"total_clicks"`
	CreatedAt   time.Time            `json:"created_at"`
	ExpiresAt   *time.Time           `json:"expires_at,omitempty"`
	IsActive    bool                 `json:"is_active"`
	Clicks      []ClickAnalyticsData `json:"clicks"`
	Summary     *AnalyticsSummary    `json:"summary,omitempty"`
}

// ClickAnalyticsData represents individual click data
type ClickAnalyticsData struct {
	ID         uint      `json:"id"`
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

// AnalyticsSummary provides aggregated analytics data
type AnalyticsSummary struct {
	TotalClicks     int64               `json:"total_clicks"`
	UniqueIPs       int64               `json:"unique_ips"`
	TopUserAgents   []UserAgentCount    `json:"top_user_agents"`
	TopCountries    []CountryCount      `json:"top_countries"`
	TopBrowsers     []BrowserCount      `json:"top_browsers"`
	TopOS           []OSCount           `json:"top_os"`
	ClickTimeline   []ClickTimelineData `json:"click_timeline"`
	DeviceBreakdown DeviceBreakdown     `json:"device_breakdown"`
}

// UserAgentCount represents count of clicks by user agent
type UserAgentCount struct {
	UserAgent string `json:"user_agent"`
	Count     int64  `json:"count"`
}

// CountryCount represents count of clicks by country
type CountryCount struct {
	Country string `json:"country"`
	Count   int64  `json:"count"`
}

// BrowserCount represents count of clicks by browser
type BrowserCount struct {
	Browser string `json:"browser"`
	Count   int64  `json:"count"`
}

// OSCount represents count of clicks by operating system
type OSCount struct {
	OS    string `json:"os"`
	Count int64  `json:"count"`
}

// ClickTimelineData represents clicks over time
type ClickTimelineData struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

// DeviceBreakdown represents device type distribution
type DeviceBreakdown struct {
	Desktop int64 `json:"desktop"`
	Mobile  int64 `json:"mobile"`
	Tablet  int64 `json:"tablet"`
	Other   int64 `json:"other"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

// RedirectRequest represents the request data when redirecting
type RedirectRequest struct {
	UserAgent string `json:"user_agent"`
	IPAddress string `json:"ip_address"`
	Referer   string `json:"referer"`
}
