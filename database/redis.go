package database

import (
	"be_dashboard/config"
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

func ConnectRedis() {

	cfg := config.AppConfig

	Redis = redis.NewClient(&redis.Options{
		Addr:     cfg.RedisHost + ":" + cfg.RedisPort,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := Redis.Ping(ctx).Result()

	if err != nil {
		panic("Failed connect Redis : " + err.Error())
	}

	fmt.Println("Redis connected successfully! 🚀")
}