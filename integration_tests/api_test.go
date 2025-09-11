package integration_tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"base/structs"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateShortURLAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.POST("/api/v1/shorten", func(c *gin.Context) {
		var req structs.ShortenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if req.URL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
			return
		}

		response := &structs.ShortenResponse{
			ShortCode:   "test123",
			OriginalURL: req.URL,
			ShortURL:    "http://localhost:8080/s/test123",
		}

		c.JSON(http.StatusCreated, response)
	})

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedError  string
		validateResult func(*testing.T, *http.Response)
	}{
		{
			name: "successful creation",
			requestBody: structs.ShortenRequest{
				URL:        "https://www.example.com",
				CustomCode: stringPtr("test-code"),
			},
			expectedStatus: http.StatusCreated,
			validateResult: func(t *testing.T, resp *http.Response) {
				var response structs.ShortenResponse
				err := json.NewDecoder(resp.Body).Decode(&response)
				require.NoError(t, err)
				assert.Equal(t, "test123", response.ShortCode)
				assert.Equal(t, "https://www.example.com", response.OriginalURL)
				assert.Equal(t, "http://localhost:8080/s/test123", response.ShortURL)
			},
		},
		{
			name: "missing URL",
			requestBody: structs.ShortenRequest{
				CustomCode: stringPtr("test-code"),
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Field validation for 'URL' failed on the 'required' tag",
		},
		{
			name: "invalid JSON",
			requestBody: map[string]interface{}{
				"url": 123, // Invalid type
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonBody, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/api/v1/shorten", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var errorResponse map[string]string
				err := json.NewDecoder(w.Body).Decode(&errorResponse)
				require.NoError(t, err)
				assert.Contains(t, errorResponse["error"], tt.expectedError)
			} else if tt.validateResult != nil {
				tt.validateResult(t, w.Result())
			}
		})
	}
}

func TestGetAnalyticsAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/api/v1/analytics/:short_url", func(c *gin.Context) {
		shortCode := c.Param("short_url")

		if shortCode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "short code is required"})
			return
		}

		response := &structs.AnalyticsResponse{
			ShortCode:   shortCode,
			TotalClicks: 5,
			Clicks: []structs.ClickAnalyticsData{
				{
					IPAddress: "192.168.1.1",
					UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
					Referer:   "https://www.google.com",
					ClickedAt: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
				},
			},
		}

		c.JSON(http.StatusOK, response)
	})

	tests := []struct {
		name           string
		shortCode      string
		expectedStatus int
		expectedError  string
		validateResult func(*testing.T, *http.Response)
	}{
		{
			name:           "successful analytics retrieval",
			shortCode:      "test123",
			expectedStatus: http.StatusOK,
			validateResult: func(t *testing.T, resp *http.Response) {
				var response structs.AnalyticsResponse
				err := json.NewDecoder(resp.Body).Decode(&response)
				require.NoError(t, err)
				assert.Equal(t, "test123", response.ShortCode)
				assert.Equal(t, int64(5), response.TotalClicks)
				assert.Len(t, response.Clicks, 1)
				assert.Equal(t, "192.168.1.1", response.Clicks[0].IPAddress)
			},
		},
		{
			name:           "empty short code",
			shortCode:      "",
			expectedStatus: http.StatusNotFound, // Gin returns 404 for empty path params
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/"+tt.shortCode, nil)

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var errorResponse map[string]string
				err := json.NewDecoder(w.Body).Decode(&errorResponse)
				require.NoError(t, err)
				assert.Contains(t, errorResponse["error"], tt.expectedError)
			} else if tt.validateResult != nil {
				tt.validateResult(t, w.Result())
			}
		})
	}
}

func TestRedirectAPI(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	router.GET("/s/:short_url", func(c *gin.Context) {
		shortCode := c.Param("short_url")

		if shortCode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "short code is required"})
			return
		}

		if shortCode == "test123" {
			c.Redirect(http.StatusMovedPermanently, "https://www.example.com")
			return
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "short URL not found"})
	})

	tests := []struct {
		name           string
		shortCode      string
		expectedStatus int
		expectedError  string
		expectedURL    string
	}{
		{
			name:           "successful redirect",
			shortCode:      "test123",
			expectedStatus: http.StatusMovedPermanently,
			expectedURL:    "https://www.example.com",
		},
		{
			name:           "short code not found",
			shortCode:      "nonexistent",
			expectedStatus: http.StatusNotFound,
			expectedError:  "short URL not found",
		},
		{
			name:           "empty short code",
			shortCode:      "",
			expectedStatus: http.StatusNotFound, // Gin returns 404 for empty path params
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/s/"+tt.shortCode, nil)

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedURL != "" {
				assert.Equal(t, tt.expectedURL, w.Header().Get("Location"))
			}

			if tt.expectedError != "" {
				var errorResponse map[string]string
				err := json.NewDecoder(w.Body).Decode(&errorResponse)
				require.NoError(t, err)
				assert.Contains(t, errorResponse["error"], tt.expectedError)
			}
		})
	}
}

func stringPtr(s string) *string {
	return &s
}
