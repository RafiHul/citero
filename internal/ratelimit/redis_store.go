package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const keyPrefix = "citero:rl:"

var incrWithWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
local ttl = redis.call("PTTL", KEYS[1])
if ttl < 0 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
    ttl = tonumber(ARGV[1])
end
return {current, ttl}
`)

var getWithTTLScript = redis.NewScript(`
local val = redis.call("GET", KEYS[1])
if not val then
    return {0, 0}
end
local ttl = redis.call("PTTL", KEYS[1])
if ttl < 0 then
    ttl = 0
end
return {tonumber(val), ttl}
`)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(ctx context.Context, redisURL string) (*RedisStore, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse REDIS_URL: %w", err)
	}

	client := redis.NewClient(opts)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := client.Ping(pingCtx).Err(); err != nil {
		_ = client.Close()
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStore{client: client}, nil
}

func (r *RedisStore) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, time.Duration, error) {
	count, ttl, err := r.incrWindow(ctx, key, window)
	if err != nil {
		return false, 0, err
	}
	return count <= limit, ttl, nil
}

func (r *RedisStore) RecordFailure(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	return r.incrWindow(ctx, key, window)
}

func (r *RedisStore) GetFailures(ctx context.Context, key string) (int64, time.Duration, error) {
	res, err := getWithTTLScript.Run(ctx, r.client, []string{keyPrefix + key}).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	if len(res) != 2 {
		return 0, 0, fmt.Errorf("invalid Redis Lua script response")
	}
	return res[0], time.Duration(res[1]) * time.Millisecond, nil
}

func (r *RedisStore) Reset(ctx context.Context, key string) error {
	return r.client.Del(ctx, keyPrefix+key).Err()
}

func (r *RedisStore) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *RedisStore) Close() error {
	if r.client == nil {
		return nil
	}
	return r.client.Close()
}

func (r *RedisStore) incrWindow(ctx context.Context, key string, window time.Duration) (int64, time.Duration, error) {
	windowMs := window.Milliseconds()
	if windowMs <= 0 {
		windowMs = 1000
	}
	res, err := incrWithWindowScript.Run(ctx, r.client, []string{keyPrefix + key}, windowMs).Int64Slice()
	if err != nil {
		return 0, 0, err
	}
	if len(res) != 2 {
		return 0, 0, fmt.Errorf("invalid Redis Lua script response")
	}
	return res[0], time.Duration(res[1]) * time.Millisecond, nil
}
