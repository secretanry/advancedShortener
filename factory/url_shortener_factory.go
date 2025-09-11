package factory

import (
	"base/modules/pg"
	"base/repositories"
	"base/services/cache"
	"base/services/url_shortener"
)

// URLShortenerServiceFactory creates URL shortener services with proper dependencies
type URLShortenerServiceFactory struct{}

// NewURLShortenerServiceFactory creates a new URL shortener service factory
func NewURLShortenerServiceFactory() *URLShortenerServiceFactory {
	return &URLShortenerServiceFactory{}
}

// CreateService creates a URL shortener service with all dependencies
func (f *URLShortenerServiceFactory) CreateService() url_shortener.URLShortenerService {
	// Get WBF database from global instance
	wbfDB := pg.GetWBF()
	if wbfDB == nil {
		panic("WBF database not initialized - cannot create URL shortener service")
	}

	// Create repository
	repo := repositories.NewURLShortenerRepository(wbfDB)

	// Get Redis client
	redisClient := cache.GetRedisClient()
	var cacheService url_shortener.URLShortenerCache
	if redisClient != nil {
		cacheService = url_shortener.NewURLShortenerCache(redisClient)
	}

	// Create service
	return url_shortener.NewURLShortenerService(repo, cacheService)
}
