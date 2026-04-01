package redis_adapter

import (
	"context"
	"fmt"

	"github.com/BralyVN/optima-enduser-backend-core/share/helper"
	"github.com/golibs-starter/golib/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

// NewRedisClient creates and initializes Redis client with lifecycle hooks
func NewRedisClient(lc fx.Lifecycle, props *Properties) (*redis.Client, error) {
	log.Infof("NewRedisClient called - Enabled: %v, Host: %s, Port: %d", props.Enabled, props.Host, props.Port)

	if !props.Enabled {
		log.Warn("Redis is disabled in configuration")
		helper.DisableRedis()
		return nil, nil
	}

	addr := fmt.Sprintf("%s:%d", props.Host, props.Port)

	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: props.Password,
		DB:       props.DB,
	})

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if !props.Enabled {
				log.Info("Redis is disabled, skipping initialization")
				return nil
			}

			log.Infof("Connecting to Redis at %s...", addr)

			// Test connection
			if err := client.Ping(ctx).Err(); err != nil {
				log.Errorf("Failed to connect to Redis: %v", err)
				return fmt.Errorf("failed to ping Redis: %w", err)
			}

			// Initialize the global redis helper
			helper.InitRedis(addr, props.Password, props.DB)

			log.Infof("Redis connected successfully at %s (DB: %d)", addr, props.DB)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			if !props.Enabled {
				return nil
			}

			log.Info("Closing Redis connection...")
			if err := client.Close(); err != nil {
				log.Errorf("Error closing Redis connection: %v", err)
				return err
			}
			log.Info("Redis connection closed successfully")
			return nil
		},
	})

	return client, nil
}
