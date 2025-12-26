package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Host      string
	Port      string
	RedisHost string
	RedisPort string
	RedisTTL  int
	Timeout   int
}

func NewConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Printf(".env file not found: %v", err)
	}

	host, err := getEnv("HOST")
	if err != nil {
		host = "localhost"
		log.Println("couldn't get 'HOST' from environment variable, default host is used:", host)
	}

	port, err := getEnv("PORT")
	if err != nil {
		port = "8080"
		log.Println("couldn't get 'PORT' from environment variable, default port is used:", port)
	}

	redisHost, err := getEnv("REDIS_HOST")
	if err != nil {
		redisHost = "localhost"
		log.Println("couldn't get 'REDIS_HOST' from environment variable, default host is used:", redisHost)
	}

	redisPort, err := getEnv("REDIS_PORT")
	if err != nil {
		redisPort = "6379"
		log.Println("couldn't get 'REDIS_PORT' from environment variable, default port is used:", redisPort)
	}

	ttl := 24 * 60 * 60
	if envVal, err := getEnv("TTL"); err == nil {
		if val, err := strconv.Atoi(envVal); err == nil {
			if val < 0 {
				log.Println("invalid redis TTL: must be positive")
			} else {
				ttl = val
			}
		}
	} else {
		log.Printf("couldn't get 'TTL' from environment variable, default value %d sec is used\n", ttl)
	}

	timeout := 5
	if envVal, err := getEnv("TIMEOUT"); err == nil {
		if val, err := strconv.Atoi(envVal); err == nil {
			if val < 0 {
				log.Println("invalid timeout: must be positive")
			} else {
				timeout = val
			}
		}
	} else {
		log.Printf("couldn't get 'TIMEOUT' from environment variable, default value %d sec is used\n", timeout)
	}

	return &Config{
		Host:      host,
		Port:      port,
		RedisPort: redisPort,
		RedisHost: redisHost,
		RedisTTL:  ttl,
		Timeout:   timeout,
	}
}

func getEnv(key string) (string, error) {
	value := os.Getenv(key)
	if value == "" {
		return "", fmt.Errorf("environment variable %s not set", key)
	}
	return value, nil
}
