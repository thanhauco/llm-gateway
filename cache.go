package main

import (
	"context"
	"encoding/json"
	"time"
	"github.com/redis/go-redis/v9"
)

type Cache struct {
	db  *redis.Client
	ttl time.Duration
}

func NewCache(addr string) *Cache {
	return &Cache{
		db:  redis.NewClient(&redis.Options{Addr: addr}),
		ttl: 5 * time.Minute,
	}
}

func (c *Cache) Get(key string) (*Response, error) {
	data, err := c.db.Get(context.Background(), key).Result()
	if err != nil {
		return nil, err
	}
	var r Response
	json.Unmarshal([]byte(data), &r)
	return &r, nil
}

func (c *Cache) Set(key string, val *Response) {
	data, _ := json.Marshal(val)
	c.db.Set(context.Background(), key, data, c.ttl)
}
