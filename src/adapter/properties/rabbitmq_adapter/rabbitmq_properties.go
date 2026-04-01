package rabbitmq_adapter

import "os"

// Properties holds RabbitMQ connection configuration.
type Properties struct {
	Enabled bool
	URL     string
}

// NewProperties reads RabbitMQ config from environment variables.
// Supports: RABBITMQ_ENABLED, RABBITMQ_URL
func NewProperties() (*Properties, error) {
	return &Properties{
		Enabled: os.Getenv("RABBITMQ_ENABLED") == "true",
		URL:     getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/"),
	}, nil
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
