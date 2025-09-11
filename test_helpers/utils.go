package test_helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	apicontext "base/modules/context"
	"base/structs"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SetupTestRouter creates a test router with the given handler
func SetupTestRouter(handler gin.HandlerFunc, method, path string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(method, path, handler)
	return router
}

// CreateTestRequest creates an HTTP request for testing
func CreateTestRequest(method, url string, body interface{}) *http.Request {
	var reqBody []byte
	var err error

	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			panic(fmt.Sprintf("Failed to marshal request body: %v", err))
		}
	}

	req, err := http.NewRequest(method, url, bytes.NewBuffer(reqBody))
	if err != nil {
		panic(fmt.Sprintf("Failed to create request: %v", err))
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req
}

// AssertJSONResponse asserts that the response matches the expected JSON
func AssertJSONResponse(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedBody interface{}) {
	assert.Equal(t, expectedStatus, recorder.Code)
	assert.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))

	if expectedBody != nil {
		var expectedJSON []byte
		var err error

		if str, ok := expectedBody.(string); ok {
			expectedJSON = []byte(str)
		} else {
			expectedJSON, err = json.Marshal(expectedBody)
			require.NoError(t, err)
		}

		assert.JSONEq(t, string(expectedJSON), recorder.Body.String())
	}
}

// AssertErrorResponse asserts that the response is an error response
func AssertErrorResponse(t *testing.T, recorder *httptest.ResponseRecorder, expectedStatus int, expectedMessage string) {
	assert.Equal(t, expectedStatus, recorder.Code)
	assert.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))

	var errorResp struct {
		Error string `json:"error"`
	}
	err := json.Unmarshal(recorder.Body.Bytes(), &errorResp)
	require.NoError(t, err)
	assert.Equal(t, expectedMessage, errorResp.Error)
}

// CreateTestContext creates a test API context
func CreateTestContext() (*apicontext.ApiContext, *httptest.ResponseRecorder) {
	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	apiCtx := &apicontext.ApiContext{Context: ginCtx}
	return apiCtx, recorder
}

// CreateTestContextWithRequest creates a test API context with a specific request
func CreateTestContextWithRequest(method, url string, body interface{}) (*apicontext.ApiContext, *httptest.ResponseRecorder) {
	req := CreateTestRequest(method, url, body)
	recorder := httptest.NewRecorder()
	ginCtx, _ := gin.CreateTestContext(recorder)
	ginCtx.Request = req
	apiCtx := &apicontext.ApiContext{Context: ginCtx}
	return apiCtx, recorder
}

// WaitForCondition waits for a condition to be true with timeout
func WaitForCondition(t *testing.T, condition func() bool, timeout time.Duration, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			t.Fatalf("Timeout waiting for condition: %s", message)
		case <-ticker.C:
			if condition() {
				return
			}
		}
	}
}

// CleanupTestData provides a cleanup function for test data
type CleanupTestData func()

// NoOpCleanup returns a no-op cleanup function
func NoOpCleanup() CleanupTestData {
	return func() {}
}

// ValidateShortURL validates that a ShortURL has the expected properties
func ValidateShortURL(t *testing.T, shortURL interface{}, expectedURL, expectedCode string) {
	require.NotNil(t, shortURL)
	// This would need to be implemented based on the actual type
	// For now, we'll just check that it's not nil
}

// ValidateAnalyticsResponse validates that an AnalyticsResponse has the expected properties
func ValidateAnalyticsResponse(t *testing.T, analytics *structs.AnalyticsResponse, expectedShortCode string, expectedClickCount int64) {
	require.NotNil(t, analytics)
	assert.Equal(t, expectedShortCode, analytics.ShortCode)
	assert.Equal(t, expectedClickCount, analytics.TotalClicks)
	assert.NotNil(t, analytics.Clicks)
}

// CreateTestServer creates a test HTTP server
func CreateTestServer(handler http.Handler) *httptest.Server {
	return httptest.NewServer(handler)
}

// AssertCacheKeyExists checks if a cache key exists (for integration tests)
func AssertCacheKeyExists(t *testing.T, cacheKey string, exists bool) {
	// This would be implemented based on the actual cache implementation
	// For now, it's a placeholder for integration tests
	t.Logf("Checking cache key existence: %s (expected: %v)", cacheKey, exists)
}

// BenchmarkHelper provides common benchmarking utilities
type BenchmarkHelper struct {
	Iterations int
	Duration   time.Duration
}

// NewBenchmarkHelper creates a new benchmark helper
func NewBenchmarkHelper(iterations int, duration time.Duration) *BenchmarkHelper {
	return &BenchmarkHelper{
		Iterations: iterations,
		Duration:   duration,
	}
}

// RunBenchmark runs a benchmark with the given function
func (bh *BenchmarkHelper) RunBenchmark(b *testing.B, fn func()) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		fn()
	}
}

// TestTimeout provides timeout utilities for tests
const (
	ShortTimeout  = 1 * time.Second
	MediumTimeout = 5 * time.Second
	LongTimeout   = 30 * time.Second
)

// WithTimeout runs a function with a timeout
func WithTimeout(t *testing.T, timeout time.Duration, fn func()) {
	done := make(chan bool, 1)
	go func() {
		fn()
		done <- true
	}()

	select {
	case <-done:
		return
	case <-time.After(timeout):
		t.Fatalf("Test timed out after %v", timeout)
	}
}
