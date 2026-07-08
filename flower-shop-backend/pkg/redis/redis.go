package redis

import (
	"flower-shop-backend/configs"
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

var Client *redis.Client
var ctx = context.Background()

func InitRedis() error {
	cfg := configs.AppConfig.Redis
	Client = redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	if err := Client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("connect redis failed: %v", err)
	}

	return nil
}

func CloseRedis() error {
	return Client.Close()
}

// Set 设置键值对
func Set(key string, value interface{}, expiration int) error {
	return Client.Set(ctx, key, value, expiration).Err()
}

// Get 获取值
func Get(key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// Del 删除键
func Del(keys ...string) error {
	return Client.Del(ctx, keys...).Err()
}

// Exists 检查键是否存在
func Exists(key string) (bool, error) {
	result, err := Client.Exists(ctx, key).Result()
	return result > 0, err
}

// SetEX 设置带过期时间的键
func SetEX(key string, value interface{}, second int64) error {
	return Client.SetEX(ctx, key, value, second).Err()
}

// HSet 设置 hash 字段
func HSet(key string, field string, value interface{}) error {
	return Client.HSet(ctx, key, field, value).Err()
}

// HGet 获取 hash 字段
func HGet(key string, field string) (string, error) {
	return Client.HGet(ctx, key, field).Result()
}

// HGetAll 获取所有 hash 字段
func HGetAll(key string) (map[string]string, error) {
	return Client.HGetAll(ctx, key).Result()
}

// SAdd 添加集合成员
func SAdd(key string, members ...interface{}) error {
	return Client.SAdd(ctx, key, members...).Err()
}

// SMembers 获取集合所有成员
func SMembers(key string) ([]string, error) {
	return Client.SMembers(ctx, key).Result()
}

// Incr 自增
func Incr(key string) (int64, error) {
	return Client.Incr(ctx, key).Result()
}

// Expire 设置过期时间
func Expire(key string, second int64) error {
	return Client.Expire(ctx, key, second).Err()
}
