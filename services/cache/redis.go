package cache

import (
	"context"
	"fmt"

	"base/modules/config"

	"github.com/wb-go/wbf/redis"
)

var redisClient *redis.Client

func InitRedis() error {
	cfg := config.GetConfig()
	if cfg == nil {
		client := redis.New("localhost:6379", "", 0)
		redisClient = client
		return nil
	}

	redisAddr := fmt.Sprintf("%s:%d", cfg.RedisHost, cfg.RedisPort)

	client := redis.New(redisAddr, cfg.RedisPassword, cfg.RedisDB)
	redisClient = client

	return nil
}

func GetRedisClient() *redis.Client {
	return redisClient
}

func HealthCheck(ctx context.Context) error {
	if redisClient == nil {
		return ErrRedisNotInitialized
	}

	_, err := redisClient.Client.Ping(ctx).Result()
	if err != nil {
		return err
	}
	return nil
}

type CacheHealthChecker struct{}

func NewCacheHealthChecker() *CacheHealthChecker {
	return &CacheHealthChecker{}
}

func (c *CacheHealthChecker) HealthCheck(ctx context.Context) error {
	return HealthCheck(ctx)
}
