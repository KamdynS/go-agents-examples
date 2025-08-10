//go:build adapters_redis

package store

import (
	"time"

	redisstore "github.com/KamdynS/go-agents/memory/redis"
	rds "github.com/redis/go-redis/v9"
)

func NewRedisClient(addr string) *rds.Client {
	return rds.NewClient(&rds.Options{Addr: addr})
}

func NewConversationStore(client *rds.Client, prefix string, ttl time.Duration) *redisstore.ConversationStore {
	return redisstore.NewConversationStore(client, prefix, ttl)
}
