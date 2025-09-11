package routing

import (
	"base/container"
)

func mountURLShortenerRoutes(r *Route) {
	serviceContainer := container.NewServiceContainer()
	urlShortenerHandlers := serviceContainer.GetURLShortenerHandlers()

	// URL Shortener routes
	r.Group("/api/v1", func() {
		// Create short URL
		r.Post("/shorten", urlShortenerHandlers.ShortenURL)

		// Get short URL info
		r.Get("/info/:short_url", urlShortenerHandlers.GetShortURLInfo)

		// Get analytics
		r.Get("/analytics/:short_url", urlShortenerHandlers.GetAnalytics)
	})

	// Redirect route (no API prefix for cleaner URLs)
	r.Get("/s/:short_url", urlShortenerHandlers.RedirectURL)
}
