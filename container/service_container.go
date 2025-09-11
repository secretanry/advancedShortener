package container

import (
	"base/factory"
	"base/handlers"
	"base/services/url_shortener"
)

type ServiceContainer struct {
	urlShortenerService  url_shortener.URLShortenerService
	urlShortenerHandlers *handlers.URLShortenerHandlers
}

func NewServiceContainer() *ServiceContainer {
	// Create service factory
	serviceFactory := factory.NewURLShortenerServiceFactory()

	// Create URL shortener service
	urlShortenerService := serviceFactory.CreateService()

	// Create URL shortener handlers with proper dependency injection
	urlShortenerHandlers := handlers.NewURLShortenerHandlers(urlShortenerService)

	return &ServiceContainer{
		urlShortenerService:  urlShortenerService,
		urlShortenerHandlers: urlShortenerHandlers,
	}
}

// NewServiceContainerWithService creates a service container with a custom URL shortener service
// This is useful for testing or when you need to inject a specific service implementation
func NewServiceContainerWithService(urlShortenerService url_shortener.URLShortenerService) *ServiceContainer {
	// Create URL shortener handlers with the provided service
	urlShortenerHandlers := handlers.NewURLShortenerHandlers(urlShortenerService)

	return &ServiceContainer{
		urlShortenerService:  urlShortenerService,
		urlShortenerHandlers: urlShortenerHandlers,
	}
}

func (c *ServiceContainer) GetURLShortenerService() url_shortener.URLShortenerService {
	return c.urlShortenerService
}

func (c *ServiceContainer) GetURLShortenerHandlers() *handlers.URLShortenerHandlers {
	return c.urlShortenerHandlers
}
