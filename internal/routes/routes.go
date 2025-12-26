package routes

import (
	"shortener/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(h *handler.Handler) *gin.Engine {
	router := gin.New()

	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	router.POST("/short_url", h.ShortURL)
	router.GET("/:slug", h.RedirectToUrl)

	return router
}
