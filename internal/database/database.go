package database

import (
	"context"
	"fmt"
	"log"
	"shortener/internal/config"
	"time"

	"github.com/redis/go-redis/v9"
)

func NewDatabase(cfg *config.Config) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf("%s:%s", cfg.RedisHost, cfg.RedisPort),
	})

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Timeout)*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Printf("couldn't connect to redis: %v\n", err.Error())
		return nil, fmt.Errorf("couldn't connect to redis: %w\n", err)
	}
	log.Println("successfully connect to redis")
	return client, nil
}
