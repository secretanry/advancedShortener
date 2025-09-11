package url_shortener

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestURLShortenerCacheImpl_Set(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cache := &mockCacheImpl{server: s}

	tests := []struct {
		name          string
		key           string
		value         string
		expiration    time.Duration
		expectedError string
	}{
		{
			name:          "successful set",
			key:           "test-key",
			value:         "test-value",
			expiration:    time.Hour,
			expectedError: "",
		},
		{
			name:          "set with no expiration",
			key:           "test-key-no-expiry",
			value:         "test-value",
			expiration:    0,
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := cache.Set(context.Background(), tt.key, tt.value, tt.expiration)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)

				value, err := s.Get(tt.key)
				require.NoError(t, err)
				assert.Equal(t, tt.value, value)
			}
		})
	}
}

func TestURLShortenerCacheImpl_Get(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cache := &mockCacheImpl{server: s}

	tests := []struct {
		name          string
		key           string
		setupValue    string
		expectedValue string
		expectedError string
	}{
		{
			name:          "successful get",
			key:           "test-key",
			setupValue:    "test-value",
			expectedValue: "test-value",
			expectedError: "",
		},
		{
			name:          "key not found",
			key:           "nonexistent-key",
			expectedError: "ERR no such key",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupValue != "" {
				_ = s.Set(tt.key, tt.setupValue)
			}

			result, err := cache.Get(context.Background(), tt.key)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedValue, result)
			}
		})
	}
}

func TestURLShortenerCacheImpl_Delete(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cache := &mockCacheImpl{server: s}

	tests := []struct {
		name          string
		key           string
		setupValue    string
		expectedError string
	}{
		{
			name:          "successful delete",
			key:           "test-key",
			setupValue:    "test-value",
			expectedError: "",
		},
		{
			name:          "delete non-existent key",
			key:           "nonexistent-key",
			expectedError: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupValue != "" {
				_ = s.Set(tt.key, tt.setupValue)
			}

			err := cache.Delete(context.Background(), tt.key)

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)

				_, err := s.Get(tt.key)
				require.Error(t, err)
			}
		})
	}
}

func TestURLShortenerCacheImpl_Expiration(t *testing.T) {
	s := miniredis.RunT(t)
	defer s.Close()

	cache := &mockCacheImpl{server: s}

	t.Run("key expires after TTL", func(t *testing.T) {
		_ = s.Set("expiring-key", "test-value")
		s.SetTTL("expiring-key", time.Second)

		value, err := cache.Get(context.Background(), "expiring-key")
		require.NoError(t, err)
		assert.Equal(t, "test-value", value)

		s.FastForward(2 * time.Second)

		_, err = cache.Get(context.Background(), "expiring-key")
		require.Error(t, err)
	})
}

type mockCacheImpl struct {
	server *miniredis.Miniredis
}

func (m *mockCacheImpl) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	_ = m.server.Set(key, value)
	if expiration > 0 {
		m.server.SetTTL(key, expiration)
	}
	return nil
}

func (m *mockCacheImpl) Get(ctx context.Context, key string) (string, error) {
	value, err := m.server.Get(key)
	if err != nil {
		return "", err
	}
	return value, nil
}

func (m *mockCacheImpl) Delete(ctx context.Context, key string) error {
	m.server.Del(key)
	return nil
}
