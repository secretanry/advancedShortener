package url_shortener

import (
	"context"
	"fmt"
	"time"

	"github.com/wb-go/wbf/redis"
	"github.com/wb-go/wbf/retry"

	"base/modules/monitoring"
)

// URLShortenerCacheImpl implements the URLShortenerCache interface using WBF Redis
type URLShortenerCacheImpl struct {
	redisClient *redis.Client
}

// NewURLShortenerCache creates a new URL shortener cache
func NewURLShortenerCache(redisClient *redis.Client) URLShortenerCache {
	return &URLShortenerCacheImpl{
		redisClient: redisClient,
	}
}

// Set stores a value in cache with expiration
func (c *URLShortenerCacheImpl) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("key", key).
		Dur("expiration", expiration).
		Msg("Setting cache value")

	if c.redisClient == nil {
		logger.Error().Msg("Redis client not initialized")
		return fmt.Errorf("Redis client not initialized")
	}

	// Use WBF retry mechanism
	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	err := retry.Do(func() error {
		// Use the underlying Redis client directly since SetWithRetry might not work as expected
		return c.redisClient.Client.Set(ctx, key, value, expiration).Err()
	}, retryStrategy)

	if err != nil {
		logger.Error().
			Str("key", key).
			Err(err).
			Msg("Failed to set cache value")
		return err
	}

	logger.Debug().
		Str("key", key).
		Msg("Cache value set successfully")

	return nil
}

// Get retrieves a value from cache
func (c *URLShortenerCacheImpl) Get(ctx context.Context, key string) (string, error) {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("key", key).
		Msg("Getting cache value")

	if c.redisClient == nil {
		logger.Error().Msg("Redis client not initialized")
		return "", fmt.Errorf("Redis client not initialized")
	}

	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	var value string
	err := retry.Do(func() error {
		var err error
		// Use the underlying Redis client directly
		value, err = c.redisClient.Client.Get(ctx, key).Result()
		return err
	}, retryStrategy)

	if err != nil {
		logger.Debug().
			Str("key", key).
			Err(err).
			Msg("Cache miss or error")
		return "", err
	}

	logger.Debug().
		Str("key", key).
		Msg("Cache hit")

	return value, nil
}

// Delete removes a value from cache
func (c *URLShortenerCacheImpl) Delete(ctx context.Context, key string) error {
	logger := monitoring.GetLogger()
	logger.Debug().
		Str("key", key).
		Msg("Deleting cache value")

	if c.redisClient == nil {
		logger.Error().Msg("Redis client not initialized")
		return fmt.Errorf("Redis client not initialized")
	}

	retryStrategy := retry.Strategy{
		Attempts: 3,
		Delay:    time.Second,
		Backoff:  2,
	}

	err := retry.Do(func() error {
		// WBF Redis doesn't have DelWithRetry, so we'll use the underlying client
		return c.redisClient.Client.Del(ctx, key).Err()
	}, retryStrategy)

	if err != nil {
		logger.Error().
			Str("key", key).
			Err(err).
			Msg("Failed to delete cache value")
		return err
	}

	logger.Debug().
		Str("key", key).
		Msg("Cache value deleted successfully")

	return nil
}
