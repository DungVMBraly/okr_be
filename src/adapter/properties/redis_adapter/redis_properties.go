package redis_adapter

import "os"

// Properties holds Redis connection configuration.
type Properties struct {
	Enabled  bool
	Host     string
	Port     int
	Password string
	DB       int
}

// NewRedisProperties reads Redis config from environment variables.
// Supports: REDIS_ENABLED, REDIS_HOST, REDIS_PORT, REDIS_PASSWORD, REDIS_DB
func NewRedisProperties() (*Properties, error) {
	return &Properties{
		Enabled:  os.Getenv("REDIS_ENABLED") == "true",
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnvInt("REDIS_PORT", 6379),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       getEnvInt("REDIS_DB", 0),
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		var n int
		for _, c := range v {
			if c >= '0' && c <= '9' {
				n = n*10 + int(c-'0')
			} else {
				return defaultVal
			}
		}
		return n
	}
	return defaultVal
}
