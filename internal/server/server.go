package server

import (
	"fmt"
	"log"
	"shortener/internal/config"
	"shortener/internal/handler"
	"shortener/internal/routes"
	"shortener/internal/service"

	"github.com/gin-gonic/gin"
)

type Server struct {
	cfg    *config.Config
	router *gin.Engine
}

func NewServer(cfg *config.Config) (*Server, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config is nil")
	}

	service, err := service.NewRedisService(cfg)
	if err != nil {
		return nil, fmt.Errorf("couldn't create service: %w", err)
	}

	handler := handler.NewHandler(cfg, service)
	if handler == nil {
		return nil, fmt.Errorf("failed to create a server handler")
	}
	log.Println("server handler was created successfully")

	router := routes.SetupRouter(handler)

	return &Server{cfg: cfg, router: router}, nil
}

func (s *Server) Start() error {
	address := fmt.Sprintf("%s:%s", s.cfg.Host, s.cfg.Port)
	return s.router.Run(address)
}
