package main

import (
	"log"
	"net/http"
	"shortener/internal/config"
	"shortener/internal/server"
)

func main() {
	cfg := config.NewConfig()

	log.Printf("=== Server Configuration ===\n")
	log.Printf("Host: %s\n", cfg.Host)
	log.Printf("Port: %s\n", cfg.Port)
	log.Printf("Redis Host: %s\n", cfg.RedisHost)
	log.Printf("Redis Port: %s\n", cfg.RedisPort)
	log.Printf("Server Timeout: %d seconds\n", cfg.Timeout)
	log.Printf("===========================\n")

	srv, err := server.NewServer(cfg)
	if err != nil {
		log.Fatalf("error when creating server %v\n", err)
	}

	if err := srv.Start(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed %v\n", err)
	}
	log.Println("server started successfully")
}
