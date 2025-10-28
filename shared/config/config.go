package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	App         AppConfig         `mapstructure:"app"`
	RateLimiter RateLimiterConfig `mapstructure:"rate_limiter"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
}

type AppConfig struct {
	Env string `mapstructure:"env"`
}

type RateLimiterConfig struct {
	Storage           string         `mapstructure:"storage"`
	Algorithm         string         `mapstructure:"algorithm"`
	IPLimit           int            `mapstructure:"ip_limit"`
	TokenDefaultLimit int            `mapstructure:"token_default_limit"`
	BlockDuration     int            `mapstructure:"block_duration"`
	TokenLimits       map[string]int `mapstructure:"token_limits"`
	MetricsEnabled    bool           `mapstructure:"metrics_enabled"`
	HeadersEnabled    bool           `mapstructure:"headers_enabled"`
	Redis             RedisConfig    `mapstructure:"redis"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

func Load() *Config {
	viper.AutomaticEnv()

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("HOST", "0.0.0.0")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("RATE_LIMITER_STORAGE", "redis")
	viper.SetDefault("RATE_LIMITER_ALGORITHM", "sliding_window")
	viper.SetDefault("RATE_LIMIT_IP", 10)
	viper.SetDefault("RATE_LIMIT_TOKEN_DEFAULT", 100)
	viper.SetDefault("RATE_LIMIT_BLOCK_DURATION", 300)
	viper.SetDefault("RATE_LIMITER_METRICS_ENABLED", true)
	viper.SetDefault("RATE_LIMITER_HEADERS_ENABLED", true)
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)

	if _, err := os.Stat(".env"); err == nil {
		viper.SetConfigFile(".env")
		viper.SetConfigType("env")

		if err := viper.ReadInConfig(); err != nil {
			log.Printf("Warning: Found .env file but could not read it: %v", err)
		} else {
			log.Println("Configuration loaded from .env file")
		}
	} else {
		log.Println("No .env file found, using environment variables and defaults")
	}

	var config Config
	config.Server.Port = viper.GetString("PORT")
	config.Server.Host = viper.GetString("HOST")
	config.App.Env = viper.GetString("ENV")
	config.RateLimiter.Storage = viper.GetString("RATE_LIMITER_STORAGE")
	config.RateLimiter.Algorithm = viper.GetString("RATE_LIMITER_ALGORITHM")
	config.RateLimiter.IPLimit = viper.GetInt("RATE_LIMIT_IP")
	config.RateLimiter.TokenDefaultLimit = viper.GetInt("RATE_LIMIT_TOKEN_DEFAULT")
	config.RateLimiter.BlockDuration = viper.GetInt("RATE_LIMIT_BLOCK_DURATION")
	config.RateLimiter.MetricsEnabled = viper.GetBool("RATE_LIMITER_METRICS_ENABLED")
	config.RateLimiter.HeadersEnabled = viper.GetBool("RATE_LIMITER_HEADERS_ENABLED")
	config.RateLimiter.Redis.Host = viper.GetString("REDIS_HOST")
	config.RateLimiter.Redis.Port = viper.GetString("REDIS_PORT")
	config.RateLimiter.Redis.Password = viper.GetString("REDIS_PASSWORD")
	config.RateLimiter.Redis.DB = viper.GetInt("REDIS_DB")

	config.RateLimiter.TokenLimits = make(map[string]int)
	for _, key := range viper.AllKeys() {
		if len(key) > 17 && key[:17] == "rate_limit_token_" && key != "rate_limit_token_default" {
			tokenName := key[17:]
			limit := viper.GetInt(key)
			if limit > 0 {
				config.RateLimiter.TokenLimits[tokenName] = limit
			}
		}
	}

	return &config
}
