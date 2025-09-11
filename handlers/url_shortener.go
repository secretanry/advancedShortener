package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"base/modules/context"
	"base/services/url_shortener"
	"base/structs"
)

type URLShortenerHandlers struct {
	service url_shortener.URLShortenerService
}

func NewURLShortenerHandlers(service url_shortener.URLShortenerService) *URLShortenerHandlers {
	return &URLShortenerHandlers{
		service: service,
	}
}

// ShortenURL handles POST /shorten
// @Summary Create a short URL
// @Description Creates a shortened URL from the provided original URL
// @Tags url-shortener
// @Accept json
// @Produce json
// @Param request body structs.ShortenRequest true "Shorten request"
// @Success 201 {object} structs.ShortenResponse
// @Failure 400 {object} structs.ErrorResponse
// @Failure 500 {object} structs.ErrorResponse
// @Router /shorten [post]
func (h *URLShortenerHandlers) ShortenURL(ctx *context.ApiContext) {
	var req structs.ShortenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Error:   "Invalid request",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	response, err := h.service.CreateShortURL(ctx.Request.Context(), &req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Error:   "Failed to create short URL",
			Message: err.Error(),
			Code:    http.StatusBadRequest,
		})
		return
	}

	ctx.JSON(http.StatusCreated, response)
}

// RedirectURL handles GET /s/{short_url}
// @Summary Redirect to original URL
// @Description Redirects to the original URL associated with the short code
// @Tags url-shortener
// @Param short_url path string true "Short URL code"
// @Success 302 {string} string "Redirect"
// @Failure 404 {object} structs.ErrorResponse
// @Failure 410 {object} structs.ErrorResponse
// @Router /s/{short_url} [get]
func (h *URLShortenerHandlers) RedirectURL(ctx *context.ApiContext) {
	shortCode := ctx.Param("short_url")
	if shortCode == "" {
		ctx.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Error:   "Short code is required",
			Message: "Short code parameter cannot be empty",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get original URL
	originalURL, err := h.service.GetOriginalURL(ctx.Request.Context(), shortCode)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			ctx.JSON(http.StatusNotFound, structs.ErrorResponse{
				Error:   "Short URL not found",
				Message: "The requested short URL does not exist",
				Code:    http.StatusNotFound,
			})
		} else if strings.Contains(err.Error(), "expired") {
			ctx.JSON(http.StatusGone, structs.ErrorResponse{
				Error:   "Short URL expired",
				Message: "The requested short URL has expired",
				Code:    http.StatusGone,
			})
		} else if strings.Contains(err.Error(), "inactive") {
			ctx.JSON(http.StatusGone, structs.ErrorResponse{
				Error:   "Short URL inactive",
				Message: "The requested short URL is no longer active",
				Code:    http.StatusGone,
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, structs.ErrorResponse{
				Error:   "Internal server error",
				Message: err.Error(),
				Code:    http.StatusInternalServerError,
			})
		}
		return
	}

	// Record the click
	clickReq := &structs.RedirectRequest{
		UserAgent: ctx.GetHeader("User-Agent"),
		IPAddress: ctx.ClientIP(),
		Referer:   ctx.GetHeader("Referer"),
	}

	if err := h.service.RecordClick(ctx.Request.Context(), shortCode, clickReq); err != nil {
		// Log error but don't fail the redirect
		// In production, you might want to use a proper logger
		_ = err
	}

	// Redirect to original URL
	ctx.Redirect(http.StatusFound, originalURL)
}

// GetAnalytics handles GET /analytics/{short_url}
// @Summary Get analytics for a short URL
// @Description Retrieves analytics data for the specified short URL
// @Tags url-shortener
// @Param short_url path string true "Short URL code"
// @Param limit query int false "Limit number of click records returned" default(100)
// @Produce json
// @Success 200 {object} structs.AnalyticsResponse
// @Failure 404 {object} structs.ErrorResponse
// @Failure 500 {object} structs.ErrorResponse
// @Router /analytics/{short_url} [get]
func (h *URLShortenerHandlers) GetAnalytics(ctx *context.ApiContext) {
	shortCode := ctx.Param("short_url")
	if shortCode == "" {
		ctx.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Error:   "Short code is required",
			Message: "Short code parameter cannot be empty",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Parse limit parameter
	limit := 100 // default limit
	if limitStr := ctx.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	analytics, err := h.service.GetAnalytics(ctx.Request.Context(), shortCode, limit)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			ctx.JSON(http.StatusNotFound, structs.ErrorResponse{
				Error:   "Short URL not found",
				Message: "The requested short URL does not exist",
				Code:    http.StatusNotFound,
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, structs.ErrorResponse{
				Error:   "Failed to get analytics",
				Message: err.Error(),
				Code:    http.StatusInternalServerError,
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, analytics)
}

// GetShortURLInfo handles GET /info/{short_url}
// @Summary Get short URL information
// @Description Retrieves basic information about a short URL without detailed analytics
// @Tags url-shortener
// @Param short_url path string true "Short URL code"
// @Produce json
// @Success 200 {object} structs.ShortenResponse
// @Failure 404 {object} structs.ErrorResponse
// @Failure 500 {object} structs.ErrorResponse
// @Router /info/{short_url} [get]
func (h *URLShortenerHandlers) GetShortURLInfo(ctx *context.ApiContext) {
	shortCode := ctx.Param("short_url")
	if shortCode == "" {
		ctx.JSON(http.StatusBadRequest, structs.ErrorResponse{
			Error:   "Short code is required",
			Message: "Short code parameter cannot be empty",
			Code:    http.StatusBadRequest,
		})
		return
	}

	// Get basic info (this would need to be implemented in the service)
	// For now, we'll use the analytics endpoint but limit to 0 clicks
	analytics, err := h.service.GetAnalytics(ctx.Request.Context(), shortCode, 0)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			ctx.JSON(http.StatusNotFound, structs.ErrorResponse{
				Error:   "Short URL not found",
				Message: "The requested short URL does not exist",
				Code:    http.StatusNotFound,
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, structs.ErrorResponse{
				Error:   "Failed to get short URL info",
				Message: err.Error(),
				Code:    http.StatusInternalServerError,
			})
		}
		return
	}

	// Convert analytics response to basic info response
	response := &structs.ShortenResponse{
		ShortURL:    "/s/" + analytics.ShortCode,
		OriginalURL: analytics.OriginalURL,
		ShortCode:   analytics.ShortCode,
		CreatedAt:   analytics.CreatedAt,
		ExpiresAt:   analytics.ExpiresAt,
	}

	ctx.JSON(http.StatusOK, response)
}
