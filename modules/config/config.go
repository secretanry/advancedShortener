package config

import (
	"context"
	"fmt"

	"github.com/wb-go/wbf/config"
)

var conf *Config

type Config struct {
	*config.Config
	AppPort     int    `mapstructure:"APP_PORT"`
	RunMode     string `mapstructure:"RUN_MODE"`
	DbType      string `mapstructure:"DB_TYPE"`
	DbHost      string `mapstructure:"DB_HOST"`
	DbPort      int    `mapstructure:"DB_PORT"`
	DbUser      string `mapstructure:"DB_USER"`
	DbPass      string `mapstructure:"DB_PASS"`
	DbName      string `mapstructure:"DB_NAME"`
	MetricsPort int    `mapstructure:"METRICS_PORT"`

	RedisHost     string `mapstructure:"REDIS_HOST"`
	RedisPort     int    `mapstructure:"REDIS_PORT"`
	RedisPassword string `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int    `mapstructure:"REDIS_DB"`

	DefaultShortCodeLength int `mapstructure:"DEFAULT_SHORT_CODE_LENGTH"`
	MaxShortCodeLength     int `mapstructure:"MAX_SHORT_CODE_LENGTH"`
	CacheExpirationHours   int `mapstructure:"CACHE_EXPIRATION_HOURS"`
}

func (c *Config) Init(_ chan error) error {
	c.Config = config.New()

	c.setDefaults()

	configFile := c.getConfigFile()
	if err := c.Config.Load(configFile); err != nil {
		return fmt.Errorf("error loading config from %s: %v", configFile, err)
	}

	if err := c.Config.Unmarshal(c); err != nil {
		return fmt.Errorf("unable to decode into struct: %v", err)
	}

	if err := c.validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %v", err)
	}

	conf = c
	return nil
}

func (c *Config) SuccessfulMessage() string {
	return "Config successfully initialized"
}

func (c *Config) Shutdown(_ context.Context) error {
	return nil
}

func GetConfig() *Config {
	return conf
}

func (c *Config) setDefaults() {
	if c.AppPort == 0 {
		c.AppPort = 8080
	}
	if c.RunMode == "" {
		c.RunMode = "development"
	}

	if c.DbType == "" {
		c.DbType = "postgres"
	}
	if c.DbHost == "" {
		c.DbHost = "localhost"
	}
	if c.DbPort == 0 {
		c.DbPort = 5432
	}
	if c.DbUser == "" {
		c.DbUser = "postgres"
	}
	if c.DbName == "" {
		c.DbName = "url_shortener"
	}

	if c.RedisHost == "" {
		c.RedisHost = "localhost"
	}
	if c.RedisPort == 0 {
		c.RedisPort = 6379
	}
	if c.RedisDB == 0 {
		c.RedisDB = 0
	}

	if c.MetricsPort == 0 {
		c.MetricsPort = 8081
	}

	if c.DefaultShortCodeLength == 0 {
		c.DefaultShortCodeLength = 6
	}
	if c.MaxShortCodeLength == 0 {
		c.MaxShortCodeLength = 20
	}
	if c.CacheExpirationHours == 0 {
		c.CacheExpirationHours = 24
	}
}

func (c *Config) validate() error {
	if c.DbHost == "" {
		return fmt.Errorf("database host is required")
	}
	if c.DbUser == "" {
		return fmt.Errorf("database user is required")
	}
	if c.DbName == "" {
		return fmt.Errorf("database name is required")
	}
	return nil
}

func (c *Config) getConfigFile() string {
	env := c.RunMode
	if env == "" {
		env = "development"
	}

	switch env {
	case "production":
		return "configs/production.env"
	case "staging":
		return "configs/staging.env"
	case "development":
		return "configs/development.env"
	default:
		return "configs/development.env"
	}
}
