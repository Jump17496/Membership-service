package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/go-redis/redis/v9"
	"github.com/spf13/viper"

	"repo.blockfint.com/kbao/kbao-membership-service/logger"
)

var RedisPool *redis.Client

func Init() {
	host := viper.GetString("Redis.Host")
	port := viper.GetString("Redis.Port")
	password := viper.GetString("Redis.Password")
	maxConnection := viper.GetInt("Redis.MaxConnection")

	addr := fmt.Sprintf("%s:%s", host, port)

	RedisPool = redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           0,
		PoolSize:     maxConnection,
		MinIdleConns: 10,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := RedisPool.Ping(ctx).Result()
	if err != nil {
		logger.Logger.Errorf("Unable to connect to Redis: %s\n", err)
		return
	}

	logger.Logger.Info("Redis connection initialized successfully")
}

func ShutDown() {
	if RedisPool != nil {
		RedisPool.Close()
		logger.Logger.Info("Redis connection closed")
	}
}
