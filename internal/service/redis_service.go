package service

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"shortener/internal/config"
	"shortener/internal/database"
	"shortener/internal/errors"
	"shortener/internal/utils"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	redisDB *redis.Client
	cfg     *config.Config
}

var _ Service = (*RedisService)(nil)

func NewRedisService(cfg *config.Config) (*RedisService, error) {
	r, err := database.NewDatabase(cfg)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errors.ErrDatabaseConnection, err)
	}

	return &RedisService{
		redisDB: r,
		cfg:     cfg,
	}, nil
}

func (r *RedisService) Get(slug string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(r.cfg.Timeout)*time.Second)
	defer cancel()

	originalURL, err := r.redisDB.Get(ctx, slug).Result()
	if err != nil {
		if err == redis.Nil {
			return "", fmt.Errorf("%w: slug not found", errors.ErrSlugNotFound)
		}
		log.Printf("error when getting slug: '%s' from redis: %v\n", slug, err)
		return "", err
	}
	log.Printf("retrieved url: '%s' from redis\n", originalURL)
	return originalURL, nil
}

func (r *RedisService) Create(originalURL string) (string, error) {
	if parsed, err := url.Parse(originalURL); err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("%w: invalid URL format", errors.ErrInvalidUrlFormat)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(r.cfg.Timeout)*time.Second)
	defer cancel()

	if existingSlug, err := r.redisDB.Get(ctx, "url:"+originalURL).Result(); err == nil {
		log.Printf("returned existing slug: %s", existingSlug)
		return existingSlug, nil
	}

	slug := utils.RandomSlug()
	for r.redisDB.Exists(ctx, slug).Val() > 0 {
		log.Printf("found existing slug: %s in redis. recreate\n", slug)
		slug = utils.RandomSlug()
	}

	ttl := time.Duration(r.cfg.RedisTTL) * time.Second

	pipe := r.redisDB.Pipeline()
	pipe.Set(ctx, slug, originalURL, ttl)
	pipe.Set(ctx, "url:"+originalURL, slug, 0)

	if _, err := pipe.Exec(ctx); err != nil {
		log.Printf("error when setting key: '%s' to redis: %v\n", slug, err)
		return "", fmt.Errorf("%w: %v", errors.ErrDatabaseSave, err)
	}

	log.Printf("slug: '%s' for url: '%s' successfully saved\n", slug, originalURL)
	return slug, nil
}

func (r *RedisService) Close() error {
	if r.redisDB != nil {
		if err := r.redisDB.Close(); err != nil {
			return fmt.Errorf("%w: %v", errors.ErrDatabaseClose, err)
		}
	}
	return nil
}
