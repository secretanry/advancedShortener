package url_shortener

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"

	"base/modules/monitoring"
	"base/structs"
)

// URLShortenerServiceImpl implements the URLShortenerService interface
type URLShortenerServiceImpl struct {
	repo  URLShortenerRepository
	cache URLShortenerCache
}

// NewURLShortenerService creates a new URL shortener service
func NewURLShortenerService(repo URLShortenerRepository, cache URLShortenerCache) URLShortenerService {
	return &URLShortenerServiceImpl{
		repo:  repo,
		cache: cache,
	}
}

// CreateShortURL creates a new short URL
func (s *URLShortenerServiceImpl) CreateShortURL(ctx context.Context, req *structs.ShortenRequest) (*structs.ShortenResponse, error) {
	logger := monitoring.GetLogger()
	logger.Info().
		Str("url", req.URL).
		Interface("custom_code", req.CustomCode).
		Interface("expires_at", req.ExpiresAt).
		Msg("Creating short URL")

	// Validate URL
	if err := s.ValidateURL(req.URL); err != nil {
		logger.Error().
			Str("url", req.URL).
			Err(err).
			Msg("URL validation failed")
		return nil, err
	}

	// Normalize URL
	normalizedURL := req.URL
	if !strings.HasPrefix(normalizedURL, "http://") && !strings.HasPrefix(normalizedURL, "https://") {
		normalizedURL = "https://" + normalizedURL
	}

	// Validate custom code if provided
	if req.CustomCode != nil {
		if err := s.ValidateCustomCode(*req.CustomCode); err != nil {
			return nil, err
		}

		// Check if custom code already exists
		existing, err := s.repo.GetShortURLByCustomCode(ctx, *req.CustomCode)
		if err == nil && existing != nil {
			return nil, fmt.Errorf("custom code '%s' is already taken", *req.CustomCode)
		}
	}

	// Parse expiration time if provided
	var expiresAt *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		parsedTime, err := s.parseExpirationTime(*req.ExpiresAt)
		if err != nil {
			return nil, fmt.Errorf("invalid expiration time format: %v", err)
		}
		if parsedTime.Before(time.Now()) {
			return nil, fmt.Errorf("expiration time cannot be in the past")
		}
		expiresAt = &parsedTime
	}

	// Generate short code
	var shortCode string
	var err error

	if req.CustomCode != nil {
		shortCode = *req.CustomCode
	} else {
		// Generate unique short code
		for attempts := 0; attempts < 10; attempts++ {
			shortCode, err = s.GenerateShortCode(6)
			if err != nil {
				return nil, fmt.Errorf("failed to generate short code: %v", err)
			}

			// Check if code already exists
			existing, err := s.repo.GetShortURLByCode(ctx, shortCode)
			if err != nil {
				break // Code is available
			}
			if existing == nil {
				break // Code is available
			}
		}
		if err != nil {
			return nil, fmt.Errorf("failed to generate unique short code after 10 attempts")
		}
	}

	// Create short URL record
	shortURL := &ShortURL{
		ShortCode:   shortCode,
		OriginalURL: normalizedURL,
		CustomCode:  req.CustomCode,
		ExpiresAt:   expiresAt,
		IsActive:    true,
		ClickCount:  0,
	}

	if err := s.repo.CreateShortURL(ctx, shortURL); err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Str("original_url", normalizedURL).
			Err(err).
			Msg("Failed to create short URL in database")
		return nil, fmt.Errorf("failed to create short URL: %v", err)
	}

	// Cache the short URL
	s.cacheShortURL(ctx, shortURL)

	logger.Info().
		Str("short_code", shortCode).
		Str("original_url", normalizedURL).
		Bool("custom_code", req.CustomCode != nil).
		Msg("Short URL created successfully")

	// Build response
	response := shortURL.ToResponse()
	return response, nil
}

// GetOriginalURL retrieves the original URL for a short code
func (s *URLShortenerServiceImpl) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("short_code", shortCode).
		Msg("Retrieving original URL")

	// Try cache first
	cachedURL := s.getCachedURL(ctx, shortCode)
	if cachedURL != "" {
		logger.Debug().
			Str("short_code", shortCode).
			Msg("URL found in cache")
		return cachedURL, nil
	}

	// Get from database
	shortURL, err := s.repo.GetShortURLByCode(ctx, shortCode)
	if err != nil {
		logger.Warn().
			Str("short_code", shortCode).
			Err(err).
			Msg("Short URL not found in database")
		return "", fmt.Errorf("short URL not found: %v", err)
	}

	// Check if expired
	if shortURL.ExpiresAt != nil && shortURL.ExpiresAt.Before(time.Now()) {
		logger.Warn().
			Str("short_code", shortCode).
			Time("expires_at", *shortURL.ExpiresAt).
			Msg("Short URL has expired")
		return "", fmt.Errorf("short URL has expired")
	}

	// Check if active
	if !shortURL.IsActive {
		logger.Warn().
			Str("short_code", shortCode).
			Msg("Short URL is inactive")
		return "", fmt.Errorf("short URL is inactive")
	}

	// Cache the result
	s.cacheShortURL(ctx, shortURL)

	logger.Debug().
		Str("short_code", shortCode).
		Str("original_url", shortURL.OriginalURL).
		Msg("Original URL retrieved successfully")

	return shortURL.OriginalURL, nil
}

// RecordClick records a click on a short URL
func (s *URLShortenerServiceImpl) RecordClick(ctx context.Context, shortCode string, req *structs.RedirectRequest) error {
	logger := monitoring.GetLogger()
	logger.Info().
		Str("short_code", shortCode).
		Str("user_agent", req.UserAgent).
		Str("ip_address", req.IPAddress).
		Msg("Recording click")

	// Get short URL
	shortURL, err := s.repo.GetShortURLByCode(ctx, shortCode)
	if err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Err(err).
			Msg("Failed to find short URL for click recording")
		return fmt.Errorf("short URL not found: %v", err)
	}

	// Increment click count
	if err := s.repo.IncrementClickCount(ctx, shortURL.ID); err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Uint("short_url_id", shortURL.ID).
			Err(err).
			Msg("Failed to increment click count")
		return fmt.Errorf("failed to increment click count: %v", err)
	}

	// Parse user agent for device/browser info
	deviceType, browser, os := s.parseUserAgent(req.UserAgent)

	// Create analytics record
	analytics := &ClickAnalytics{
		ShortURLID: shortURL.ID,
		UserAgent:  req.UserAgent,
		IPAddress:  req.IPAddress,
		Referer:    req.Referer,
		DeviceType: deviceType,
		Browser:    browser,
		OS:         os,
	}

	if err := s.repo.CreateClickAnalytics(ctx, analytics); err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Uint("short_url_id", shortURL.ID).
			Err(err).
			Msg("Failed to record click analytics")
		return fmt.Errorf("failed to record click analytics: %v", err)
	}

	logger.Info().
		Str("short_code", shortCode).
		Uint("short_url_id", shortURL.ID).
		Str("device_type", deviceType).
		Str("browser", browser).
		Str("os", os).
		Msg("Click recorded successfully")

	return nil
}

// GetAnalytics retrieves analytics for a short URL
func (s *URLShortenerServiceImpl) GetAnalytics(ctx context.Context, shortCode string, limit int) (*structs.AnalyticsResponse, error) {
	logger := monitoring.GetLogger()
	logger.Info().
		Str("short_code", shortCode).
		Int("limit", limit).
		Msg("Retrieving analytics")

	// Get short URL
	shortURL, err := s.repo.GetShortURLByCode(ctx, shortCode)
	if err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Err(err).
			Msg("Failed to find short URL for analytics")
		return nil, fmt.Errorf("short URL not found: %v", err)
	}

	// Get click analytics
	analytics, err := s.repo.GetClickAnalyticsByShortURLID(ctx, shortURL.ID, limit)
	if err != nil {
		logger.Error().
			Str("short_code", shortCode).
			Uint("short_url_id", shortURL.ID).
			Err(err).
			Msg("Failed to retrieve click analytics")
		return nil, fmt.Errorf("failed to get analytics: %v", err)
	}

	logger.Info().
		Str("short_code", shortCode).
		Uint("short_url_id", shortURL.ID).
		Int("analytics_count", len(analytics)).
		Int64("total_clicks", shortURL.ClickCount).
		Msg("Analytics retrieved successfully")

	// Convert to response format
	response := shortURL.ToAnalyticsResponse(analytics)
	return response, nil
}

// GenerateShortCode generates a random short code
func (s *URLShortenerServiceImpl) GenerateShortCode(length int) (string, error) {
	if length <= 0 {
		length = 6
	}

	bytes := make([]byte, length/2+1)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	code := hex.EncodeToString(bytes)[:length]
	return code, nil
}

// ValidateURL validates if the provided URL is valid
func (s *URLShortenerServiceImpl) ValidateURL(rawURL string) error {
	if rawURL == "" {
		return fmt.Errorf("URL cannot be empty")
	}

	// Add protocol if missing
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %v", err)
	}

	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		return fmt.Errorf("URL must have a valid scheme and host")
	}

	// Check for valid schemes
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https")
	}

	return nil
}

// ValidateCustomCode validates if the custom code is valid
func (s *URLShortenerServiceImpl) ValidateCustomCode(customCode string) error {
	if customCode == "" {
		return nil // Custom code is optional
	}

	// Check length
	if len(customCode) < 3 || len(customCode) > 20 {
		return fmt.Errorf("custom code must be between 3 and 20 characters")
	}

	// Check for valid characters (alphanumeric and hyphens)
	matched, err := regexp.MatchString("^[a-zA-Z0-9-]+$", customCode)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("custom code can only contain letters, numbers, and hyphens")
	}

	// Check if it starts or ends with hyphen
	if strings.HasPrefix(customCode, "-") || strings.HasSuffix(customCode, "-") {
		return fmt.Errorf("custom code cannot start or end with a hyphen")
	}

	return nil
}

// parseExpirationTime parses expiration time from various formats
func (s *URLShortenerServiceImpl) parseExpirationTime(timeStr string) (time.Time, error) {
	// List of supported time formats
	formats := []string{
		time.RFC3339,           // "2006-01-02T15:04:05Z07:00"
		time.RFC3339Nano,       // "2006-01-02T15:04:05.999999999Z07:00"
		"2006-01-02T15:04:05Z", // "2006-01-02T15:04:05Z"
		"2006-01-02T15:04:05",  // "2006-01-02T15:04:05"
		"2006-01-02T15:04",     // "2006-01-02T15:04"
		"2006-01-02 15:04:05",  // "2006-01-02 15:04:05"
		"2006-01-02 15:04",     // "2006-01-02 15:04"
		"2006-01-02",           // "2006-01-02"
	}

	for _, format := range formats {
		if parsedTime, err := time.Parse(format, timeStr); err == nil {
			// If the format doesn't include timezone, assume UTC
			if format == "2006-01-02T15:04:05" || format == "2006-01-02T15:04" ||
				format == "2006-01-02 15:04:05" || format == "2006-01-02 15:04" ||
				format == "2006-01-02" {
				parsedTime = parsedTime.UTC()
			}
			return parsedTime, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse time '%s' with any supported format", timeStr)
}

// parseUserAgent parses user agent string to extract device, browser, and OS info
func (s *URLShortenerServiceImpl) parseUserAgent(userAgent string) (deviceType, browser, os string) {
	userAgent = strings.ToLower(userAgent)

	// Detect device type
	if strings.Contains(userAgent, "mobile") || strings.Contains(userAgent, "android") || strings.Contains(userAgent, "iphone") {
		deviceType = "mobile"
	} else if strings.Contains(userAgent, "tablet") || strings.Contains(userAgent, "ipad") {
		deviceType = "tablet"
	} else {
		deviceType = "desktop"
	}

	// Detect browser
	if strings.Contains(userAgent, "chrome") {
		browser = "Chrome"
	} else if strings.Contains(userAgent, "firefox") {
		browser = "Firefox"
	} else if strings.Contains(userAgent, "safari") {
		browser = "Safari"
	} else if strings.Contains(userAgent, "edge") {
		browser = "Edge"
	} else {
		browser = "Other"
	}

	// Detect OS
	if strings.Contains(userAgent, "windows") {
		os = "Windows"
	} else if strings.Contains(userAgent, "mac") {
		os = "macOS"
	} else if strings.Contains(userAgent, "linux") {
		os = "Linux"
	} else if strings.Contains(userAgent, "android") {
		os = "Android"
	} else if strings.Contains(userAgent, "ios") {
		os = "iOS"
	} else {
		os = "Other"
	}

	return deviceType, browser, os
}

// Cache operations
func (s *URLShortenerServiceImpl) cacheShortURL(ctx context.Context, shortURL *ShortURL) {
	if s.cache == nil {
		logger := monitoring.GetLogger()
		logger.Warn().Msg("Cache service is nil - skipping cache operation")
		return
	}

	key := fmt.Sprintf("short_url:%s", shortURL.ShortCode)
	value := shortURL.OriginalURL

	// Cache for 1 hour
	if err := s.cache.Set(ctx, key, value, time.Hour); err != nil {
		logger := monitoring.GetLogger()
		logger.Error().Err(err).Msg("Failed to cache short URL")
	}
}

func (s *URLShortenerServiceImpl) getCachedURL(ctx context.Context, shortCode string) string {
	if s.cache == nil {
		logger := monitoring.GetLogger()
		logger.Debug().Msg("Cache service is nil - skipping cache lookup")
		return ""
	}

	key := fmt.Sprintf("short_url:%s", shortCode)
	value, err := s.cache.Get(ctx, key)
	if err != nil {
		logger := monitoring.GetLogger()
		logger.Debug().
			Str("short_code", shortCode).
			Str("cache_key", key).
			Err(err).
			Msg("Cache miss or error")
		return ""
	}

	logger := monitoring.GetLogger()
	logger.Debug().
		Str("short_code", shortCode).
		Str("cache_key", key).
		Msg("Cache hit")

	return value
}
