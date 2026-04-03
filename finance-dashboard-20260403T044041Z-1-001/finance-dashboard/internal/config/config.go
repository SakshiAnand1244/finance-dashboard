// Package config centralizes all application configuration.
// Every setting is loaded from environment variables with sensible defaults,
// so the service can run locally without any .env file and still behave correctly.
package config

import (
	"finance-dashboard/pkg/utility"
	"time"
)

// Config holds every tunable parameter for the service.
// Values come from environment variables (loaded via godotenv in main.go).
// The second argument in each GetEnv call is the fallback default used when
// the env var is missing — handy for local development.
type Config struct {
	ServerPort  string // HTTP port the server listens on
	Environment string // "development", "production", or "local"

	MongoURI    string // MongoDB connection string
	MongoDBName string // database name inside MongoDB

	RedisAddress  string // host:port for Redis
	RedisPassword string // leave empty for local Redis without auth
	RedisDB       int    // Redis database index (0-15)

	JWTSecret          string        // HMAC secret for signing JWTs — MUST be changed in production
	AccessTokenExpiry  time.Duration // how long an access token stays valid (default 15m)
	RefreshTokenExpiry time.Duration // how long a refresh token stays valid (default 7 days)

	RateLimitRequests int           // max requests allowed per window per user/IP
	RateLimitWindow   time.Duration // sliding window duration for rate limiting

	CacheDashboardTTL time.Duration // how long dashboard aggregation results are cached
	CacheUserTTL      time.Duration // how long user profile data is cached
}

// Load reads all configuration from environment variables.
// It never returns an error today, but the signature keeps the door open
// for future validations (e.g. checking required fields).
func Load() (*Config, error) {
	return &Config{
		ServerPort:         utility.GetEnv("SERVER_PORT", "8080"),
		Environment:        utility.GetEnv("ENVIRONMENT", "development"),
		MongoURI:           utility.GetEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName:        utility.GetEnv("MONGO_DB_NAME", "finance_dashboard"),
		RedisAddress:       utility.GetEnv("REDIS_ADDRESS", "localhost:6379"),
		RedisPassword:      utility.GetEnv("REDIS_PASSWORD", ""),
		RedisDB:            utility.GetEnvInt("REDIS_DB", 0),
		JWTSecret:          utility.GetEnv("JWT_SECRET", "change-me-in-production"),
		AccessTokenExpiry:  utility.GetEnvDuration("ACCESS_TOKEN_EXPIRY", 15*time.Minute),
		RefreshTokenExpiry: utility.GetEnvDuration("REFRESH_TOKEN_EXPIRY", 7*24*time.Hour),
		RateLimitRequests:  utility.GetEnvInt("RATE_LIMIT_REQUESTS", 100),
		RateLimitWindow:    utility.GetEnvDuration("RATE_LIMIT_WINDOW", time.Minute),
		CacheDashboardTTL:  utility.GetEnvDuration("CACHE_DASHBOARD_TTL", 5*time.Minute),
		CacheUserTTL:       utility.GetEnvDuration("CACHE_USER_TTL", 10*time.Minute),
	}, nil
}
