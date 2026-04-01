package helper

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	rdb      *redis.Client
	ctx      = context.Background()
	disabled bool // set true khi Redis bị tắt qua config/env
)

// DisableRedis — gọi từ adapter khi props.Enabled = false, ngăn ensureInit tự connect
func DisableRedis() {
	disabled = true
}

// ensureInit tries to initialize Redis client lazily using environment variables.
// Chỉ chạy khi chưa có client VÀ chưa bị disable.
func ensureInit() {
	if disabled || rdb != nil {
		return
	}
	if v := os.Getenv("REDIS_ENABLED"); v == "false" || v == "0" {
		disabled = true
		return
	}
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		host = "localhost"
	}
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}
	password := os.Getenv("REDIS_PASSWORD")
	db := 0
	if v := os.Getenv("REDIS_DB"); v != "" {
		var parsed int
		_, _ = fmt.Sscanf(v, "%d", &parsed)
		if parsed >= 0 {
			db = parsed
		}
	}
	addr := fmt.Sprintf("%s:%s", host, port)
	defer func() { _ = recover() }()
	InitRedis(addr, password, db)
}

// InitRedis — khởi tạo Redis client
func InitRedis(addr, password string, db int) {
	fmt.Printf("[REDIS HELPER] InitRedis called - addr: %s, db: %d\n", addr, db)
	rdb = redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		PoolSize:     100,
		MinIdleConns: 20,
		MaxRetries:   3,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		panic(fmt.Sprintf("Redis connection failed: %v", err))
	}
	fmt.Println("[REDIS HELPER] Connected to Redis successfully!")
}

// SetData — lưu dữ liệu với TTL (marshal từ interface)
func SetData(key string, value interface{}, ttl time.Duration) error {
	if disabled {
		return nil
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal error: %v", err)
	}
	return rdb.Set(ctx, key, data, ttl).Err()
}

// SetJSON — lưu raw JSON bytes với TTL (không marshal lại, tiết kiệm CPU)
func SetJSON(key string, data []byte, ttl time.Duration) error {
	if disabled {
		return nil
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil
	}
	err := rdb.Set(ctx, key, data, ttl).Err()
	if err != nil {
		fmt.Printf("[REDIS SET] key=%s ttl=%s err=%v\n", key, ttl, err)
	} else {
		fmt.Printf("[REDIS SET] key=%s ttl=%s size=%d bytes\n", key, ttl, len(data))
	}
	return err
}

// GetData — lấy dữ liệu, auto xóa nếu unmarshal lỗi
func GetData[T any](key string) (*T, error) {
	if disabled {
		return nil, nil
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil, nil
	}
	val, err := rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("redis get error: %v", err)
	}
	var result T
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		_ = rdb.Del(ctx, key).Err()
		return nil, fmt.Errorf("invalid cache, key deleted: %v", err)
	}
	return &result, nil
}

// GetJSON — lấy raw JSON bytes từ Redis
func GetJSON(key string) ([]byte, bool) {
	if disabled {
		return nil, false
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil, false
	}
	data, err := rdb.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		fmt.Printf("[REDIS GET] key=%s err=%v\n", key, err)
		return nil, false
	}
	return data, true
}

// DeleteData — xóa 1 key cụ thể
func DeleteData(key string) error {
	if disabled {
		return nil
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil
	}
	return rdb.Del(ctx, key).Err()
}

// DeleteByPattern — xóa nhiều key theo pattern wildcard
func DeleteByPattern(pattern string) error {
	if disabled {
		return nil
	}
	if rdb == nil {
		ensureInit()
	}
	if rdb == nil {
		return nil
	}
	var cursor uint64
	var totalDeleted int
	for {
		keys, newCursor, err := rdb.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("scan error: %v", err)
		}
		if len(keys) > 0 {
			deleted, err := rdb.Del(ctx, keys...).Result()
			if err != nil {
				return fmt.Errorf("delete error: %v", err)
			}
			totalDeleted += int(deleted)
		}
		cursor = newCursor
		if cursor == 0 {
			break
		}
	}
	fmt.Printf("Deleted %d keys with pattern '%s'\n", totalDeleted, pattern)
	return nil
}
