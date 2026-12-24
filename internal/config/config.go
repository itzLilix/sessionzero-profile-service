package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort  string
	DatabaseURL string
	MigrateURL  string
	MinPoolSize int64
	MaxPoolSize int64
	JWTSecret   string
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
	// How long a refresh token still works after it was exchanged. Tabs share the
	// cookie, so two of them can send the same token at once; without the grace
	// period the slower one would get a 401 and log the user out everywhere.
	RefreshTokenGrace    time.Duration
	TokenCleanupInterval time.Duration
	// Failed logins allowed per IP and email within FailedLoginWindow.
	MaxFailedLogins   int64
	FailedLoginWindow time.Duration
	ShutdownTimeout   time.Duration
	UploadDir         string
	PublicBaseURL     string
	MaxUploadSize     int64
	InternalToken     string
	Env               Environment
}

type Environment string

var (
	DevEnv  Environment = "dev"
	ProdEnv Environment = "prod"
)

func Load() *Config {
	JWTSecret := getEnv("JWT_SECRET", "")
	if JWTSecret == "" {
		panic("JWT_SECRET is required")
	}

	internalToken := getEnv("INTERNAL_TOKEN", "")
	if internalToken == "" {
		panic("INTERNAL_TOKEN is required")
	}

	return &Config{
		ServerPort:           getEnv("SERVER_PORT", "3000"),
		DatabaseURL:          getEnv("POSTGRES_URL", ""),
		MigrateURL:           getEnv("MIGRATE_URL", ""),
		JWTSecret:            JWTSecret,
		AccessTTL:            getEnvDuration("ACCESS_TTL", 15*time.Minute),
		RefreshTTL:           getEnvDuration("REFRESH_TTL", 30*24*time.Hour),
		RefreshTokenGrace:    getEnvDuration("REFRESH_TOKEN_GRACE", 30*time.Second),
		TokenCleanupInterval: getEnvDuration("TOKEN_CLEANUP_INTERVAL", time.Hour),
		MaxFailedLogins:      getEnvInt64("MAX_FAILED_LOGINS", 10),
		FailedLoginWindow:    getEnvDuration("FAILED_LOGIN_WINDOW", 5*time.Minute),
		ShutdownTimeout:      getEnvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		MinPoolSize:          getEnvInt64("MIN_POOL_SIZE", 5),
		MaxPoolSize:          getEnvInt64("MAX_POOL_SIZE", 25),
		UploadDir:            getEnv("UPLOAD_DIR", "./uploads"),
		PublicBaseURL:        getEnv("PUBLIC_BASE_URL", "http://localhost:3000"),
		MaxUploadSize:        getEnvInt64("MAX_UPLOAD_SIZE", 5*1024*1024),
		InternalToken:        internalToken,
		Env:                  DevEnv,
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvDuration reads values like "30s", "15m" or "720h".
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	parsed, err := time.ParseDuration(os.Getenv(key))
	if err != nil || parsed <= 0 {
		return defaultValue
	}
	return parsed
}

func getEnvInt64(key string, defaultValue int64) int64 {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed <= 0 {
		return defaultValue
	}
	return parsed
}
