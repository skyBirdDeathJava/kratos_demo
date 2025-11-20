package cache

import (
	"context"
	"encoding/json"
	"student/internal/conf"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-redis/redis/v8"
)

// Client Redis 客户端封装
type Client struct {
	client *redis.Client
	log    *log.Helper
}

// NewClient 创建 Redis 客户端
func NewClient(cfg *conf.Data, logger log.Logger) (*Client, func(), error) {
	redisOpt := &redis.Options{
		Addr:         cfg.Redis.Addr,
		ReadTimeout:  cfg.Redis.ReadTimeout.AsDuration(),
		WriteTimeout: cfg.Redis.WriteTimeout.AsDuration(),
	}

	if cfg.Redis.Network != "" {
		redisOpt.Network = cfg.Redis.Network
	}

	// 创建redis客户端
	rdb := redis.NewClient(redisOpt)

	// 测试连接
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		if err := rdb.Close(); err != nil {
			log.NewHelper(logger).Error("close redis error: ", err)
		}
	}

	return &Client{
		client: rdb,
		log:    log.NewHelper(log.With(logger, "module", "cache/redis")),
	}, cleanup, nil
}

// Get 获取值
func (c *Client) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

// Set 设置值
func (c *Client) Set(ctx context.Context, key string, value interface{}, expire time.Duration) error {
	return c.client.Set(ctx, key, value, expire).Err()
}

// Del 删除键
func (c *Client) Del(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

// GetObject 获取对象（自动反序列化） json数据反序列化成结构体
func (c *Client) GetObject(ctx context.Context, key string, result interface{}) error {
	val, err := c.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), result)
}

// SetObject 设置对象（自动序列化）结构体数据序列化成json数据
func (c *Client) SetObject(ctx context.Context, key string, value interface{}, expire time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.Set(ctx, key, data, expire)
}

// Exists 检查键是否存在
func (c *Client) Exists(ctx context.Context, key string) (bool, error) {
	result, err := c.client.Exists(ctx, key).Result()
	return result > 0, err
}
